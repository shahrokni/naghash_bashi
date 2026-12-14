package ascii

import (
	"fmt"
	"image"
	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
	"time"
)

func grayToChar(gray uint8) *byte {
	c := config.Get()

	if c.Conversion.ASCII.Invert == false {
		/* too light to be drawn*/
		if gray > c.Conversion.ASCII.Threshold.Light {
			return nil
		}
	} else {
		/*too dark to be drawn*/
		if gray < c.Conversion.ASCII.Threshold.Dark {
			return nil
		}
	}

	chrachterset := c.Conversion.ASCII.Characters

	if c.Conversion.ASCII.Invert {
		gray = 255 - gray
	}

	index := int(gray) * len(chrachterset) / 256
	char := chrachterset[index]
	return &char
}

// TODO: Use the bucketing feature from converter.go
func AsciiConvert(img image.Image) error {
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
		FontFamily: c.Conversion.ASCII.FontFamily,
		FontSize:   c.Conversion.ASCII.FontSize,
		Width:      c.Conversion.ASCII.SVG.Size.Width,
		Hight:      c.Conversion.ASCII.SVG.Size.Height,
	}
	svgBody.ElementBuckets = make([][]svg.SVGElement, 1)
	sampling := int(c.Conversion.ASCII.Sampling)

	for y := bounds.Min.Y; y < bounds.Max.Y; y += sampling {
		for x := bounds.Min.X; x < bounds.Max.X; x += sampling {
			cell := image.Rect(x, y, min(x+sampling, bounds.Max.X), min(y+sampling, bounds.Max.Y))
			avg := convertor.AverageGray(gray, cell)
			char := grayToChar(avg)

			if char == nil {
				continue
			}

			e := &svg.SVGElement{
				Id: fmt.Sprintf("%s-%d-%d", svg.Text, x, y),
				Text: svg.TextElement{
					Position: svg.Position{
						X: x,
						Y: y,
					},
					Value: string(*char),
				},
				ElementType: svg.Text,
			}
			id := 0
			if err := svg.AddToElementBuckets(svgBody, e, id); err != nil {
				return err
			}
		}
	}

	ts := time.Now().Format("2006-01-02_15-04-05")
	dir := fmt.Sprintf("%s_%s", ts, config.ASCII)
	if err := svg.ExportFile(svgBody, dir); err != nil {
		return err
	}
	return nil
}
