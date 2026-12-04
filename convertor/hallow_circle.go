package convertor

import (
	"fmt"
	"image"
	"naghash_bashi/config"
	"naghash_bashi/svg"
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

func HallowCircleConvert(img image.Image) error {
	c := config.Get()
	gray := toGrayScale(img)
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

	for y := bounds.Min.Y; y < bounds.Max.Y; y += sampling {
		for x := bounds.Min.X; x < bounds.Max.X; x += sampling {
			cell := image.Rect(x, y, min(x+sampling, bounds.Max.X), min(y+sampling, bounds.Max.Y))
			avg := averageGray(gray, cell)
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
			if err := svg.AddToBody(svgBody, e); err != nil {
				return err
			}

		}
	}
	ts := time.Now().Format("2006-01-02_15-04-05")
	path := fmt.Sprintf("output/output_%s_%s.svg", ts, config.HallowCircle)
	if err := svg.ExportFile(svgBody, path); err != nil {
		return err
	}
	return nil

}
