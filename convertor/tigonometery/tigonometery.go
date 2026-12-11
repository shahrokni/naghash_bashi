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

type WaveParams struct {
	Draw      bool
	Amplitude float64
}

func grayToWave(gray uint8) WaveParams {

	c := config.Get()
	t := c.Conversion.Trigonometry.Threshold
	invert := c.Conversion.Trigonometry.Invert

	skip := (invert == false && gray > t) || (invert == true && gray < t)
	if skip {
		return WaveParams{
			Draw: false,
		}
	}

	amx := c.Conversion.Trigonometry.MaxAmplitude
	d := 1 - (float64(gray) / float64(t))

	if invert {
		d = 1 - d
	}

	amp := amx * d

	return WaveParams{
		Draw:      true,
		Amplitude: amp,
	}
}

func sin(a, yStart, x, waveLength, phase float64) float64 {
	omega := 2 * math.Pi / waveLength
	return yStart + a*math.Sin(omega*x+phase)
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
	for y := b.YFrom; y < b.YTo; y += *sampling {
		for x := b.XFrom; x < b.XTo; x += *sampling {
			cell := image.Rect(x, y, min(x+*sampling, b.XTo), min(y+*sampling, b.YTo))
			avg := convertor.AverageGray(gray, cell)
			w := grayToWave(avg)
			if !w.Draw {
				continue
			}

			var d strings.Builder
			step := c.Conversion.Trigonometry.Step
			start := float64(x)
			end := float64(cell.Max.X)
			wl := c.Conversion.Trigonometry.WaveLength

			fmt.Fprintf(&d, "M %.3f %.3f ", start, sin(w.Amplitude, float64(y), start, wl, 0))

			for px := start + step; px < end; px += step {
				py := sin(w.Amplitude, float64(y), px, wl, 0)
				fmt.Fprintf(&d, "L %.3f %.3f ", px, py)
			}

			fmt.Fprintf(&d, "L %.3f %.3f", end, sin(w.Amplitude, float64(y), end, wl, 0))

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
	xChunkStep := max(1, bounds.Dx()/wn)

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
