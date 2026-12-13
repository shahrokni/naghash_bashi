package config

import (
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Sampling int

type Method string

const (
	ASCII        Method = "ascii"
	HallowCircle Method = "hallow-circle"
	Trigonometry Method = "trigonometry"
)

var cfg *Config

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

type ASCIIConfig struct {
	Sampling   Sampling  `yaml:"sampling"`
	Characters string    `yaml:"characters"`
	FontSize   int       `yaml:"fontSize"`
	FontFamily string    `yaml:"fontFamily"`
	Invert     bool      `yaml:"invert"`
	SVG        SVGConfig `yaml:"svg"`
}

type HallowCircleConfig struct {
	Sampling    Sampling  `yaml:"sampling"`
	StrokeWidth float64   `yaml:"stroke-width"`
	MaxRadius   float64   `yaml:"max-radius"`
	Invert      bool      `yaml:"invert"`
	Fill        bool      `yaml:"fill"`
	SVG         SVGConfig `yaml:"svg"`
}

type TrigonometryConfig struct {
	Sampling     Sampling        `yaml:"sampling"`
	StrokeWidth  float64         `yaml:"stroke-width"`
	Function     string          `yaml:"fn"`
	MaxAmplitude float64         `yaml:"max-amplitude"`
	WaveLength   float64         `yaml:"wave-length"`
	Step         float64         `yaml:"step"`
	Threshold    ThresholdConfig `yaml:"threshold"`
	Invert       bool            `yaml:"invert"`
	SVG          SVGConfig       `yaml:"svg"`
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

func Load() (*Config, error) {
	const path = "./config.yaml"
	file, err := os.Open(path)

	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	var loaded Config
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	if err := decoder.Decode(&loaded); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	cfg = &loaded
	return cfg, nil
}

func Get() Config {
	return *cfg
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

func (c ASCIIConfig) validate() error {
	var errs []error

	if err := c.SVG.validate(); err != nil {
		errs = append(errs, err)
	}

	if c.FontSize <= 0 || c.FontSize > 10 {
		errs = append(errs, fmt.Errorf("font size must be between 1 and 10"))
	}

	if c.Sampling <= 0 {
		errs = append(errs, fmt.Errorf("sampling must be positive"))
	}

	if len(c.Characters) == 0 {
		errs = append(errs, fmt.Errorf("characters must not be empty"))
	}

	if c.SVG.Size.Width > 100 || c.SVG.Size.Width <= 0 {
		errs = append(errs, fmt.Errorf("svg width should be between 1 and 100"))
	}

	return errors.Join(errs...)
}

func (c HallowCircleConfig) validate() error {
	var errs []error

	if err := c.SVG.validate(); err != nil {
		errs = append(errs, err)
	}

	if c.MaxRadius <= 0 {
		errs = append(errs, fmt.Errorf("invalid max radius:%f", c.MaxRadius))
	}

	if c.Sampling <= 0 {
		errs = append(errs, fmt.Errorf("sampling must be positive"))
	}

	if c.StrokeWidth <= 0 {
		return fmt.Errorf("invalid stroke width: %f", c.StrokeWidth)
	}

	return errors.Join(errs...)
}

func (c TrigonometryConfig) validate() error {
	var errs []error

	if err := c.SVG.validate(); err != nil {
		errs = append(errs, err)
	}

	if c.Function != "sin" {
		errs = append(errs, fmt.Errorf("invalid %s function ", c.Function))
	}

	if c.MaxAmplitude <= 0 {
		errs = append(errs, fmt.Errorf("invalid max-amplitude %f", c.MaxAmplitude))
	}

	if c.WaveLength <= 0 {
		errs = append(errs, fmt.Errorf("invalid max-amplitude %f", c.WaveLength))
	}

	if c.Step <= 0 {
		errs = append(errs, fmt.Errorf("invalid step %f", c.Step))
	}

	if c.Sampling <= 0 {
		errs = append(errs, fmt.Errorf("sampling must be positive"))
	}

	if c.StrokeWidth <= 0 {
		errs = append(errs, fmt.Errorf("invalid stroke-width %f", c.StrokeWidth))
	}

	if err := c.Threshold.validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

func (cfg *Config) Validate(method Method) error {
	switch method {
	case ASCII:
		return cfg.Conversion.ASCII.validate()
	case HallowCircle:
		return cfg.Conversion.HallowCircle.validate()
	case Trigonometry:
		return cfg.Conversion.Trigonometry.validate()
	default:
		return fmt.Errorf("unsupported method: %s", method)
	}
}
