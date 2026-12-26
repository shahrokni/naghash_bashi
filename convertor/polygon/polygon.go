package polygon

import (
	"fmt"
	"image"
	"naghash_bashi/config"
	"naghash_bashi/convertor"
	"naghash_bashi/svg"
	"strings"
)

type PolygonParams struct {
	Points []config.Point //local points, representing polygons. They should be adjusted in the final svg
	Scale  float64
	Rotate float64
}

func grayToTriangle(gray uint8) *PolygonParams {
	cfg := config.Get().Conversion.Polygon
	n := float64(gray) / 255.0
	scale := 1.0 * n

	r := 360.0 * n

	if cfg.Invert == false {
		scale = 1.0 - scale
	}

	return &PolygonParams{
		Points: []config.Point{{X: 0, Y: 0}, {X: 0, Y: 6}, {X: 6, Y: 0}},
		Scale:  scale,
		Rotate: r,
	}
}

func grayToSquare(gray uint8) *PolygonParams {
	//TODO
	return &PolygonParams{}
}

func grayToPentagon(gray uint8) *PolygonParams {
	//TODO
	return &PolygonParams{}
}

func grayToHexagon(gray uint8) *PolygonParams {
	//TODO
	return &PolygonParams{}
}

func grayToPolygon(gray uint8, vertices uint8) *PolygonParams {
	cfg := config.Get().Conversion.Polygon

	threshold := cfg.Threshold
	invert := cfg.Invert

	if skip := threshold.ShouldSkip(gray, invert); skip == true {
		return nil
	}

	switch vertices {
	case 3:
		t := grayToTriangle(gray)
		return t
	case 4:
		s := grayToSquare(gray)
		return s
	case 5:
		p := grayToPentagon(gray)
		return p
	case 6:
		h := grayToHexagon(gray)
		return h
	default:
		return nil
	}
}

func processBucket(pb convertor.ProcessBucket) error {
	cfg := config.Get().Conversion.Polygon
	v := cfg.Vertices
	sampling := int(pb.Sampling)

	for y := pb.Bucket.YFrom; y < pb.Bucket.YTo; y += sampling {
		for x := pb.Bucket.XFrom; x < pb.Bucket.XTo; x += sampling {

			ax := min(x+sampling, pb.Bucket.XTo)
			ay := min(y+sampling, pb.Bucket.YTo)

			cell := image.Rect(x, y, ax, ay)
			avg := convertor.AverageGray(pb.Gray, cell)
			polygon := grayToPolygon(avg, v)
			if polygon == nil {
				continue
			}

			for idx := range polygon.Points {
				polygon.Points[idx].X += ax
				polygon.Points[idx].Y += ay
			}

			var sb strings.Builder
			for _, p := range polygon.Points {
				fmt.Fprintf(&sb, "%d,%d ", p.X, p.Y)
			}

			e := &svg.SVGElement{
				Id: fmt.Sprintf("%s-%d-%d", svg.Polygon, ax, ay),
				Polygon: svg.PolygonElement{
					StrokeWidth: float64(cfg.StrokeWidth),
					Fill:        cfg.Fill,
					Points:      sb.String(),
					Scale:       polygon.Scale,
					Rotate:      polygon.Rotate,
				},
				ElementType: svg.Polygon,
				Position: config.Point{
					X: ax,
					Y: ay,
				},
			}
			svg.AddToElementBuckets(pb.SvgBody, e, pb.Id)
		}
	}
	return nil
}

func PolygonConvert(img image.Image) error {
	fmt.Printf("__Polygon__\n")
	err := convertor.Convert(img, config.Polygon, processBucket)
	if err != nil {
		return err
	}
	return nil
}
