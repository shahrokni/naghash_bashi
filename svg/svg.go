package svg

import (
	"encoding/xml"
	"errors"
	"fmt"
	"naghash_bashi/config"
	"os"
	"path/filepath"
	"strings"
)

type SVGElementType string

const (
	Group    = "group"
	Rect     = "rect"
	Ellipse  = "ellipse"
	Circle   = "circle"
	Line     = "line"
	Polyline = "polyline"
	Polygon  = "Polygon"
	Path     = "Path"
	Text     = "text"
)

type SVG struct {
	styles         map[string]map[string]string
	ElementBuckets [][]SVGElement
	ViewBox        ViewBox
	FontFamily     string
	FontSize       int
	Width          int
	Hight          int
}

type ViewBox struct {
	MinX  int
	MinY  int
	Width int
	Hight int
}

type SVGElement struct {
	Id          string
	Position    config.Point
	ElementType SVGElementType
	Class       string //todo: should be an array string
	Text        TextElement
	Circle      CircleElement
	Path        PathElement
	Polygon     PolygonElement
}

type TextElement struct {
	Value    string
	Position Position
}

type PathElement struct {
	D           string
	StrokeWidth float64
}

type CircleElement struct {
	CX          int
	CY          int
	R           float64
	Fill        bool
	StrokeWidth float64
}

type PolygonElement struct {
	Points      string
	StrokeWidth float64
	Fill        bool
	Scale       float64
	Rotate      float64
}

type Position struct {
	X int
	Y int
}

func escapeXML(value string) string {
	var builder strings.Builder
	xml.EscapeText(&builder, []byte(value))
	return builder.String()
}

func exportTextElement(element *SVGElement) string {
	te := element.Text
	output := fmt.Sprintf("<text x=\"%d\" y=\"%d\"", te.Position.X, te.Position.Y)
	// TODO Add classes
	output += fmt.Sprintf(">%s</text>", escapeXML(te.Value))
	return output
}

func exportPathElement(element *SVGElement) string {
	e := element.Path
	output := fmt.Sprintf(`<path d="%s" fill="none" stroke="black" stroke-width="%f" />`, e.D, e.StrokeWidth)
	return output
}

func exportPolygonElement(element *SVGElement) string {
	p := element.Polygon

	var fill = "none"
	if p.Fill {
		fill = "black"
	}

	s := fmt.Sprintf("scale(%f)", p.Scale)
	// r := fmt.Sprintf("rotate(%f, %d, %d)", p.Rotate,
	// 	element.Position.X,
	// 	element.Position.Y)

	transform := fmt.Sprintf("%s", s)

	output := fmt.Sprintf(`<polygon points="%s" stroke-width="%f" stroke="black" fill="%s" transform="%s" />`,
		p.Points,
		p.StrokeWidth,
		fill,
		transform)
	return output
}

func exportCircleElement(element *SVGElement) string {
	e := element.Circle
	// TODO Add classes
	var fill = "none"
	if e.Fill {
		fill = "black"
	}
	output := fmt.Sprintf(`<circle  cx="%d" cy="%d" r="%f" stroke-width="%f" fill="%s" stroke="black"/>`, e.CX, e.CY, e.R, e.StrokeWidth, fill)
	return output
}

func addTextElement(body *SVG, new *SVGElement, bucketId int) error {
	text := new.Text
	if len(text.Value) == 0 {
		return errors.New("text can not be empty")
	}

	if text.Position.X < 0 || text.Position.Y < 0 {
		return fmt.Errorf("text position X:%d and Y:%d is invalid", text.Position.X, text.Position.Y)
	}

	body.ElementBuckets[bucketId] = append(body.ElementBuckets[bucketId], *new)
	return nil
}

func addPathElement(body *SVG, new *SVGElement, bucketId int) error {
	path := new.Path

	if len(path.D) == 0 {
		return fmt.Errorf("path can not be empty")
	}
	body.ElementBuckets[bucketId] = append(body.ElementBuckets[bucketId], *new)
	return nil
}

func addPolygonElement(body *SVG, new *SVGElement, bucketId int) error {
	polygon := new.Polygon

	if len(polygon.Points) == 0 {
		return fmt.Errorf("points can not be empty")
	}

	if polygon.StrokeWidth <= 0 {
		return fmt.Errorf("invalid stroke width: %f", polygon.StrokeWidth)
	}

	body.ElementBuckets[bucketId] = append(body.ElementBuckets[bucketId], *new)
	return nil
}

func addCircleElement(body *SVG, new *SVGElement, bucketId int) error {
	circle := new.Circle
	if circle.CX < 0 || circle.CY < 0 {
		return fmt.Errorf("invalid cx:%d and cy:%d", circle.CX, circle.CY)
	}

	if circle.R <= 0 {
		return fmt.Errorf("invalid radius: %f", circle.R)
	}

	if circle.StrokeWidth <= 0 {
		return fmt.Errorf("invalid stroke width: %f", circle.StrokeWidth)
	}

	body.ElementBuckets[bucketId] = append(body.ElementBuckets[bucketId], *new)
	return nil
}

func AddToElementBuckets(svg *SVG, new *SVGElement, bucketId int) error {

	if svg == nil {
		return errors.New("body can not be nil")
	}

	if bucketId < 0 || bucketId >= len(svg.ElementBuckets) {
		return fmt.Errorf("invalid bucket ID: %d", bucketId)
	}

	if len(new.ElementType) == 0 {
		return fmt.Errorf("element type %q is not valid", new.ElementType)
	}

	if len(new.Id) == 0 {
		return fmt.Errorf("element id is not valid")
	}

	switch new.ElementType {
	case Text:
		{
			if err := addTextElement(svg, new, bucketId); err != nil {
				return err
			}
		}
	case Circle:
		{
			if err := addCircleElement(svg, new, bucketId); err != nil {
				return err
			}
		}
	case Path:
		{
			if err := addPathElement(svg, new, bucketId); err != nil {
				return err
			}
		}
	case Polygon:
		{
			if err := addPolygonElement(svg, new, bucketId); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("element type %q is not valid", new.ElementType)
	}

	return nil
}

func AddStyle(svg *SVG, style map[string]map[string]string) {}

func Export(svg *SVG) (string, error) {
	vb := svg.ViewBox
	var output strings.Builder
	fmt.Fprintf(&output, `<svg xmlns="http://www.w3.org/2000/svg"
	 width="%d%%"
	 height="%d%%"
	 viewBox="%d %d %d %d"
	 preserveAspectRatio="xMidYMid meet"
	 font-family="%s"
	 font-size="%d">`,
		svg.Width,
		svg.Hight,
		vb.MinX,
		vb.MinY,
		vb.Width,
		vb.Hight,
		svg.FontFamily,
		svg.FontSize)

	for _, b := range svg.ElementBuckets {
		for _, el := range b {
			switch el.ElementType {
			case Text:
				{
					output.WriteString(exportTextElement(&el))
				}
			case Circle:
				{
					output.WriteString(exportCircleElement(&el))
				}
			case Path:
				{
					output.WriteString(exportPathElement(&el))
				}
			case Polygon:
				{
					output.WriteString(exportPolygonElement(&el))
				}
			default:
				return "", fmt.Errorf("no exporter found for %s", el.ElementType)
			}
		}

	}
	output.WriteString("</svg>")
	return output.String(), nil
}

func ExportFile(svg *SVG, path string) error {
	output, err := Export(svg)
	if err != nil {
		return err
	}

	svgdir := fmt.Sprintf("output/%s/output.svg", path)

	if err := os.MkdirAll(filepath.Dir(svgdir), 0755); err != nil {
		return err
	}

	if err := os.WriteFile(svgdir, []byte(output), 0644); err != nil {
		return fmt.Errorf("could not create output.svg %+v", err)
	}

	return nil
}
