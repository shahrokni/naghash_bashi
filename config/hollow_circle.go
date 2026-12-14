package config

import (
	"errors"
	"fmt"
)

type HallowCircleConfig struct {
	Sampling    Sampling        `yaml:"sampling"`
	Threshold   ThresholdConfig `yaml:"threshold"`
	StrokeWidth float64         `yaml:"stroke-width"`
	MaxRadius   float64         `yaml:"max-radius"`
	Invert      bool            `yaml:"invert"`
	Fill        bool            `yaml:"fill"`
	SVG         SVGConfig       `yaml:"svg"`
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
		errs = append(errs, fmt.Errorf("invalid stroke width: %f", c.StrokeWidth))
	}

	if err := c.Threshold.validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
