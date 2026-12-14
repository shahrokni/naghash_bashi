package trigonometry

import (
	"fmt"
	"image"
	"math"
	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
	"strings"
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

func processBucket(pb convertor.ProcessBucket) error {
	cfg := config.Get()
	t := cfg.Conversion.Trigonometry.Threshold
	amx := cfg.Conversion.Trigonometry.MaxAmplitude
	i := cfg.Conversion.Trigonometry.Invert
	wl := cfg.Conversion.Trigonometry.WaveLength
	sampling := int(pb.Sampling)
	for y := pb.Bucket.YFrom; y < pb.Bucket.YTo; y += sampling {
		phase := 0.0
		previousAmplitude := 0.0
		for x := pb.Bucket.XFrom; x < pb.Bucket.XTo; x += sampling {
			cell := image.Rect(x, y, min(x+sampling, pb.Bucket.XTo), min(y+sampling, pb.Bucket.YTo))
			avg := convertor.AverageGray(pb.Gray, cell)
			w := grayToWave(avg, &t, &amx, &wl, &i)
			if !w.Draw {
				continue
			}

			var d strings.Builder
			step := cfg.Conversion.Trigonometry.Step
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
					StrokeWidth: float64(cfg.Conversion.Trigonometry.StrokeWidth),
				},
				ElementType: svg.Path,
			}

			if err := svg.AddToElementBuckets(pb.SvgBody, e, pb.Id); err != nil {
				return err
			}
		}
	}
	return nil
}

func TrigonometryConvert(img image.Image) error {
	fmt.Printf("__Trigonometry__\n")
	err := convertor.Convert(img, config.Trigonometry, processBucket)
	if err != nil {
		return err
	}
	return nil
}
