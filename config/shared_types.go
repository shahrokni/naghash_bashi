package config

import "fmt"

const (
	ASCII        Method = "ascii"
	HallowCircle Method = "hallow-circle"
	Trigonometry Method = "trigonometry"
)

type Sampling int

type Method string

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
}

type Config struct {
	Conversion   ConversionConfig `yaml:"conversion"`
	WithMetadata bool             `yaml:"with-metadata"`
}

func (c ThresholdConfig) validate() error {
	if c.Light < c.Dark {
		return fmt.Errorf("light threshold should not be less than dark threshold")
	}
	return nil
}

func (c SVGConfig) validate() error {
	if c.Size.Height > 100 || c.Size.Height <= 0 {
		return fmt.Errorf("svg height should be between 1 and 100")
	}

	if c.Size.Width > 100 || c.Size.Width <= 0 {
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
	default:
		return SVGConfig{}, fmt.Errorf("no svg config for unknown conversion-method %s", method)
	}
}
