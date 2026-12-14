package hallowCircle

import (
	"fmt"
	"image"
	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
)

/* returns a radius mapped to gray-scale */
func grayToCircle(gray uint8) *float64 {
	c := config.Get()

	if c.Conversion.HallowCircle.Invert == false {
		/* too light to be drawn*/
		if gray > c.Conversion.HallowCircle.Threshold.Light {
			return nil
		}
	} else {
		/*too dark to be drawn*/
		if gray < c.Conversion.HallowCircle.Threshold.Dark {
			return nil
		}
	}

	rmax := float64(c.Conversion.HallowCircle.MaxRadius)
	r := rmax * (1 - float64(gray)/255.0)

	if !c.Conversion.HallowCircle.Invert {
		return &r
	}
	invertedR := rmax - r
	return &invertedR
}

func processBucket(
	pb convertor.ProcessBucket) error {
	cfg := config.Get()
	sampling := int(pb.Sampling)
	for y := pb.Bucket.YFrom; y < pb.Bucket.YTo; y += sampling {
		for x := pb.Bucket.XFrom; x < pb.Bucket.XTo; x += sampling {
			cell := image.Rect(x, y, min(x+sampling, pb.Bucket.XTo), min(y+sampling, pb.Bucket.YTo))
			avg := convertor.AverageGray(pb.Gray, cell)
			r := grayToCircle(avg)
			if r == nil || *r <= 0 {
				continue
			}

			e := &svg.SVGElement{
				Id: fmt.Sprintf("%s-%d-%d", svg.Circle, x, y),
				Circle: svg.CircleElement{
					CX:          x + cell.Dx()/2,
					CY:          y + cell.Dy()/2,
					R:           *r,
					StrokeWidth: float64(cfg.Conversion.HallowCircle.StrokeWidth),
					Fill:        cfg.Conversion.HallowCircle.Fill,
				},
				ElementType: svg.Circle,
			}

			if err := svg.AddToElementBuckets(pb.SvgBody, e, pb.Id); err != nil {
				return err
			}
		}
	}
	return nil
}

func HallowCircleConvert(img image.Image) error {
	fmt.Print("__HallowCircle__\n")
	err := convertor.Convert(img, config.HallowCircle, processBucket)
	if err != nil {
		return err
	}
	return nil
}
