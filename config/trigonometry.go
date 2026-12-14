package config

import (
	"errors"
	"fmt"
)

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
