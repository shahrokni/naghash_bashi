package convertor

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"naghash_bashi/config"
	"naghash_bashi/svg"
	"os"
	"sync"
	"time"
)

type ProcessBucket struct {
	Id       int
	Bucket   Bucket
	Sampling config.Sampling
	SvgBody  *svg.SVG
	Gray     *image.Gray
}

func exportConversionConf(method config.Method, dir string) error {
	output, err := json.Marshal(config.GetConversionConfig(method))

	if err != nil {
		return fmt.Errorf("marshal config %w", err)
	}

	if output != nil {
		confJson := fmt.Sprintf("output/%s/config.json", dir)
		err = os.WriteFile(confJson, []byte(output), 0644)
	}

	if err != nil {
		return fmt.Errorf("could not persist config.json %w", err)
	}

	return nil
}

func Convert(img image.Image, method config.Method, processBucket func(pb ProcessBucket) error) error {
	fmt.Printf("__%s converter starts__\n", method)

	cfg := config.Get()
	svgcfg, err := cfg.Conversion.GetSvgConfig(method)

	if err != nil {
		return err
	}

	gray := ToGrayScale(img)
	bounds := gray.Bounds()

	svgBody := svg.SVG{
		ViewBox: svg.ViewBox{
			MinX:  bounds.Min.X,
			MinY:  bounds.Min.Y,
			Width: bounds.Dx(),
			Hight: bounds.Dy(),
		},
		Width: svgcfg.Size.Width,
		Hight: svgcfg.Size.Height,
	}

	sampling, err := cfg.Conversion.GetSampling(method)
	if err != nil {
		return err
	}

	var buckets []Bucket
	n := bounds.Dx() * bounds.Dy()
	wn := WorkerCount(n)
	s := int(sampling)

	if s <= 0 {
		return fmt.Errorf("invalid sampling: %d", s)
	}

	yChunkStep := max(1, bounds.Dy()/wn)
	yChunkStep = max(s, (yChunkStep/s)*s)
	xChunkStep := max(1, bounds.Dx())

	for y := bounds.Min.Y; y < bounds.Max.Y; y += yChunkStep {
		for x := bounds.Min.X; x < bounds.Max.X; x += xChunkStep {
			buckets = append(buckets, Bucket{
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
		fmt.Printf("bucket %d is being processed=>(%d,%d)-(%d,%d)\n",
			i,
			b.XFrom,
			b.YFrom,
			b.XTo,
			b.YTo)
		wg.Add(1)
		pb := ProcessBucket{
			Id:       i,
			Bucket:   b,
			Sampling: sampling,
			SvgBody:  &svgBody,
			Gray:     gray,
		}

		go func(pb ProcessBucket) {
			defer wg.Done()
			if err := processBucket(pb); err != nil {
				ch <- err
			}
		}(pb)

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
	dir := fmt.Sprintf("%s_%s", ts, method)
	if err := svg.ExportFile(&svgBody, dir); err != nil {
		return err
	}

	exportConversionConf(method, dir)

	return nil
}
