package trigonometry

import (
	"errors"
	"fmt"
	"image"
	"math"
	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
	"strings"
	"sync"
	"time"
)

const maxGray uint8 = 255

type WaveParams struct {
	Draw       bool
	Amplitude  float64
	WaveLength float64
}

func grayToWave(gray uint8, threshold *config.ThresholdConfig, amx *float64, waveLength *float64, invert *bool) WaveParams {

	// gray-scale is between 0 to 255
	// and the normalized value is between 0 and 1
	// 0 represents black, whereas 255 (1) represents white
	// by default a darker sample should generate a stronger Sin puls
	// meaning the amplitude should be higher and the wave length should be shorter

	if *invert == false {
		/* too light to be drawn*/
		if gray > threshold.Light {
			return WaveParams{Draw: false}
		}
	} else {
		/*too dark to be drawn*/
		if gray < threshold.Dark {
			return WaveParams{Draw: false}
		}
	}

	var k, normalized, amp, wl float64

	normalized = (float64(gray) / float64(maxGray))

	if *invert == false {
		k = 1 - normalized
	} else {
		k = normalized
	}

	amp = *amx * k
	if k == 0 {
		wl = *waveLength
	} else {
		wl = math.Max(*waveLength/k, 0.5)
	}

	return WaveParams{
		Draw:       true,
		Amplitude:  amp,
		WaveLength: wl,
	}
}

func sin(a, yStart, x, waveLength, phase float64) (float64, float64) {
	// y(x) = y₀ + A × sin(ωx + φ)
	// ω = 2π / λ
	// Amplitude determines the maximum displacement from the baseline -A<=Asin(x)<=A
	// Wave length is the horizontal distance required to complete exactly one oscillation
	// Omega responsibility is to convert the horizontal distance x into angular displacement
	// Phase determines where in oscillation the wave begins
	// Y0 is the vertical baseline around which the wave oscillates
	omega := 2 * math.Pi / waveLength
	theta := omega*x + phase
	return yStart + a*math.Sin(theta), theta
}

func interpolateAmplitude(a1, a2, d, x float64) float64 {
	if x >= d {
		return a2
	}
	m := (a2 - a1) / d
	return a1 + m*x
}

func processBucket(
	b convertor.Bucket,
	sampling *int,
	svgBody *svg.SVG,
	gray *image.Gray,
	c *config.Config,
	wg *sync.WaitGroup,
	ch chan error,
	id int) {
	defer wg.Done()
	t := c.Conversion.Trigonometry.Threshold
	amx := c.Conversion.Trigonometry.MaxAmplitude
	i := c.Conversion.Trigonometry.Invert
	wl := c.Conversion.Trigonometry.WaveLength
	for y := b.YFrom; y < b.YTo; y += *sampling {
		phase := 0.0
		previousAmplitude := 0.0
		for x := b.XFrom; x < b.XTo; x += *sampling {
			cell := image.Rect(x, y, min(x+*sampling, b.XTo), min(y+*sampling, b.YTo))
			avg := convertor.AverageGray(gray, cell)
			w := grayToWave(avg, &t, &amx, &wl, &i)
			if !w.Draw {
				continue
			}

			var d strings.Builder
			step := c.Conversion.Trigonometry.Step
			start := float64(x)
			end := float64(cell.Max.X)

			halfWidth := (end - start) / 2.0
			ip := interpolateAmplitude(previousAmplitude, w.Amplitude, halfWidth, 0)

			sy, _ := sin(ip, float64(y), 0, w.WaveLength, phase)
			fmt.Fprintf(&d, "M %.3f %.3f ", start, sy)

			for px := start + step; px < end; px += step {
				ip = interpolateAmplitude(previousAmplitude, w.Amplitude, halfWidth, px-start)
				py, _ := sin(ip, float64(y), px-start, w.WaveLength, phase)
				fmt.Fprintf(&d, "L %.3f %.3f ", px, py)
			}

			ip = interpolateAmplitude(previousAmplitude, w.Amplitude, halfWidth, end-start)
			ey, theta := sin(ip, float64(y), end-start, w.WaveLength, phase)
			fmt.Fprintf(&d, "L %.3f %.3f", end, ey)

			phase = theta
			previousAmplitude = w.Amplitude

			e := &svg.SVGElement{
				Id: fmt.Sprintf("%s-%d-%d", svg.Path, x, y),
				Path: svg.PathElement{
					D:           d.String(),
					StrokeWidth: c.Conversion.Trigonometry.StrokeWidth,
				},
				ElementType: svg.Path,
			}

			if err := svg.AddToElementBuckets(svgBody, e, &id); err != nil {
				ch <- err
			}
		}
	}
}

func TrigonometryConvert(img image.Image) error {
	fmt.Print("trigonometry convert started\n")
	c := config.Get()
	gray := convertor.ToGrayScale(img)
	bounds := gray.Bounds()

	svgBody := &svg.SVG{
		ViewBox: svg.ViewBox{
			MinX:  bounds.Min.X,
			MinY:  bounds.Min.Y,
			Width: bounds.Dx(),
			Hight: bounds.Dy(),
		},
		Width: c.Conversion.Trigonometry.SVG.Size.Width,
		Hight: c.Conversion.Trigonometry.SVG.Size.Height,
	}

	sampling := c.Conversion.Trigonometry.Sampling
	var buckets []convertor.Bucket
	n := bounds.Dx() * bounds.Dy()
	wn := convertor.WorkerCount(n)
	yChunkStep := max(1, bounds.Dy()/wn)
	yChunkStep = max(sampling, (yChunkStep/sampling)*sampling)
	xChunkStep := max(1, bounds.Dx())

	//TODO
	for y := bounds.Min.Y; y < bounds.Max.Y; y += yChunkStep {
		for x := bounds.Min.X; x < bounds.Max.X; x += xChunkStep {
			buckets = append(buckets, convertor.Bucket{
				XFrom: x,
				YFrom: y,
				XTo:   min(x+xChunkStep, bounds.Max.X),
				YTo:   min(y+yChunkStep, bounds.Max.Y),
			})
		}
	}

	svgBody.ElementBuckets = make([][]svg.SVGElement, len(buckets))

	var wg sync.WaitGroup
	ch := make(chan error)

	for i, b := range buckets {
		fmt.Printf("bucket %d is being processed - from (%d,%d) to (%d,%d)\n",
			i,
			b.XFrom,
			b.YFrom,
			b.XTo,
			b.YTo)
		wg.Add(1)
		go processBucket(b, &sampling, svgBody, gray, &c, &wg, ch, i)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var errs []error
	for err := range ch {
		errs = append(errs, err)
	}

	if len(errs) != 0 {
		return errors.Join(errs...)
	}

	ts := time.Now().Format("2006-01-02_15-04-05")
	path := fmt.Sprintf("output/output_%s_%s.svg", ts, config.Trigonometry)
	if err := svg.ExportFile(svgBody, path); err != nil {
		return err
	}
	return nil
}
