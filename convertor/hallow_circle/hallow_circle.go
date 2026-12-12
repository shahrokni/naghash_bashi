package hallowCircle

import (
	"fmt"
	"image"
	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
	"sync"
	"time"
)

/* returns a radius mapped to gray-scale */
func grayToCircle(gray uint8) float64 {
	c := config.Get()
	rmax := float64(c.Conversion.HallowCircle.MaxRadius)
	r := rmax * (1 - float64(gray)/255.0)

	if !c.Conversion.HallowCircle.Invert {
		return r
	}
	return rmax - r
}

func processBucket(
	b convertor.Bucket,
	sampling *int,
	svgBody *svg.SVG,
	gray *image.Gray,
	c *config.Config,
	wg *sync.WaitGroup,
	id int) error {
	defer wg.Done()
	for y := b.YFrom; y < b.YTo; y += *sampling {
		for x := b.XFrom; x < b.XTo; x += *sampling {
			cell := image.Rect(x, y, min(x+*sampling, b.XTo), min(y+*sampling, b.YTo))
			avg := convertor.AverageGray(gray, cell)
			r := grayToCircle(avg)
			if r == 0 {
				continue
			}

			e := &svg.SVGElement{
				Id: fmt.Sprintf("%s-%d-%d", svg.Circle, x, y),
				Circle: svg.CircleElement{
					CX:          x,
					CY:          y,
					R:           r,
					StrokeWidth: c.Conversion.HallowCircle.StrokeWidth,
					Fill:        c.Conversion.HallowCircle.Fill,
				},
				ElementType: svg.Circle,
			}

			if err := svg.AddToElementBuckets(svgBody, e, &id); err != nil {
				return err
			}
		}
	}
	return nil
}

func HallowCircleConvert(img image.Image) error {
	fmt.Print("hallow-circle convert started\n")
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
		Width: c.Conversion.HallowCircle.SVG.Size.Width,
		Hight: c.Conversion.HallowCircle.SVG.Size.Height,
	}
	sampling := c.Conversion.HallowCircle.Sampling
	var buckets []convertor.Bucket
	n := bounds.Dx() * bounds.Dy()
	wn := convertor.WorkerCount(n)
	yChunkStep := max(1, bounds.Dy()/wn)
	xChunkStep := max(1, bounds.Dx()/wn)

	for y := bounds.Min.Y; y < bounds.Max.Y; y += yChunkStep {
		for x := bounds.Min.X; x < bounds.Max.X; x += xChunkStep {
			buckets = append(buckets, convertor.Bucket{
				XFrom: x,
				YFrom: y,
				XTo:   min(x+xChunkStep, bounds.Max.X) - 1,
				YTo:   min(y+yChunkStep, bounds.Max.Y) - 1,
			})
		}
	}

	svgBody.ElementBuckets = make([][]svg.SVGElement, len(buckets))

	var wg sync.WaitGroup
	for i, b := range buckets {
		fmt.Printf("bucket %d is being processed - from (%d,%d) to (%d,%d)\n",
			i,
			b.XFrom,
			b.YFrom,
			b.XTo,
			b.YTo)
		wg.Add(1)
		go processBucket(b, &sampling, svgBody, gray, &c, &wg, i)
	}

	wg.Wait()
	ts := time.Now().Format("2006-01-02_15-04-05")
	path := fmt.Sprintf("output/output_%s_%s.svg", ts, config.HallowCircle)
	if err := svg.ExportFile(svgBody, path); err != nil {
		return err
	}
	return nil

}
