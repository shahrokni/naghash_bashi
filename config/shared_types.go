package config

import "fmt"

const (
	ASCII        Method = "ascii"
	HallowCircle Method = "hallow-circle"
	Trigonometry Method = "trigonometry"
	Polygon      Method = "polygon"
)

type Sampling int

type Method string

type StrokeWidth float64

type Point struct {
	X int
	Y int
}

type Size struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

type ThresholdConfig struct {
	Dark  uint8 `yaml:"dark"`
	Light uint8 `yaml:"light"`
}

type SVGConfig struct {
	Size Size `yaml:"size"`
}

type ConversionConfig struct {
	ASCII        ASCIIConfig        `yaml:"ascii"`
	HallowCircle HallowCircleConfig `yaml:"hallow-circle"`
	Trigonometry TrigonometryConfig `yaml:"trigonometry"`
	Polygon      PolygonConfig      `yaml:"polygon"`
}

type Config struct {
	Conversion   ConversionConfig `yaml:"conversion"`
	WithMetadata bool             `yaml:"with-metadata"`
}

func (c ThresholdConfig) ShouldSkip(gray uint8, invert bool) bool {
	// gray-scale is between 0 to 255
	// and the normalized value is between 0 and 1
	// 0 represents black, whereas 255 (1) represents white
	if invert == false {
		/* too light to be drawn*/
		if gray > c.Light {
			return true
		}
	} else {
		/*too dark to be drawn*/
		if gray < c.Dark {
			return true
		}
	}
	return false
}

func (c ThresholdConfig) validate() error {
	if c.Light < c.Dark {
		return fmt.Errorf("light threshold should not be less than dark threshold")
	}
	return nil
}

func (cfg SVGConfig) Validate() error {
	if cfg.Size.Height > 100 || cfg.Size.Height <= 0 {
		return fmt.Errorf("svg height should be between 1 and 100")
	}

	if cfg.Size.Width > 100 || cfg.Size.Width <= 0 {
		return fmt.Errorf("svg width should be between 1 and 100")
	}
	return nil
}

func (cfg ConversionConfig) GetSampling(method Method) (Sampling, error) {
	switch method {
	case ASCII:
		return cfg.ASCII.Sampling, nil
	case HallowCircle:
		return cfg.HallowCircle.Sampling, nil
	case Trigonometry:
		return cfg.Trigonometry.Sampling, nil
	case Polygon:
		return cfg.Polygon.Sampling, nil
	default:
		return 0, fmt.Errorf("no sampling config for unknown conversion-method %s", method)
	}
}

func (cfg ConversionConfig) GetSvgConfig(method Method) (SVGConfig, error) {
	switch method {
	case ASCII:
		return cfg.ASCII.SVG, nil
	case HallowCircle:
		return cfg.HallowCircle.SVG, nil
	case Trigonometry:
		return cfg.Trigonometry.SVG, nil
	case Polygon:
		return cfg.Polygon.SVG, nil
	default:
		return SVGConfig{}, fmt.Errorf("no svg config for unknown conversion-method %s", method)
	}
}

func (s Sampling) Validate() error {
	if s <= 0 {
		return fmt.Errorf("sampling should be greater than zero")
	}
	return nil
}

func (sw StrokeWidth) Validate() error {
	if sw <= 0 {
		return fmt.Errorf("stroke-width should be greater than zero")
	}
	return nil
}
