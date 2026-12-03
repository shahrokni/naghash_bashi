package convertor

import (
	"fmt"
	"image"
	"naghash_bashi/svg"
)

const charset = "@MWN%#B8&$0o*+=-;:,."

func grayToChar(gray uint8) byte {
	index := int(gray) * len(charset) / 256
	return charset[index]
}

func AsciiConvert(img image.Image) error {
	gray := toGrayScale(img)
	bounds := gray.Bounds()

	/* TODO: Read from input or config */
	svgBody := &svg.SVG{
		ViewBox: svg.ViewBox{
			MinX:  bounds.Min.X,
			MinY:  bounds.Min.Y,
			Width: bounds.Dx(),
			Hight: bounds.Dy(),
		},
		FontFamily: "monospace",
		FontSize:   4,
		Width:      100,
		Hight:      100,
	}
	const cellSize = 4

	for y := bounds.Min.Y; y < bounds.Max.Y; y += cellSize {
		for x := bounds.Min.X; x < bounds.Max.X; x += cellSize {
			cell := image.Rect(x, y, min(x+cellSize, bounds.Max.X), min(y+cellSize, bounds.Max.Y))
			avg := averageGray(gray, cell)
			char := grayToChar(avg)
			e := &svg.SVGElement{
				Id: fmt.Sprintf("%s-%d-%d", svg.Text, x, y),
				Text: svg.TextElement{
					Position: svg.Position{
						X: x,
						Y: y,
					},
					Value: string(char),
				},
				ElementType: svg.Text,
			}

			svg.AddToBody(svgBody, e)
		}
	}
	if err := svg.ExportFile(svgBody, "output.svg"); err != nil {
		return err
	}
	return nil
}
