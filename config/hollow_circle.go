package config

import (
	"errors"
	"fmt"
)

type HallowCircleConfig struct {
	Sampling    Sampling        `yaml:"sampling"`
	Threshold   ThresholdConfig `yaml:"threshold"`
	StrokeWidth StrokeWidth     `yaml:"stroke-width"`
	MaxRadius   float64         `yaml:"max-radius"`
	Invert      bool            `yaml:"invert"`
	Fill        bool            `yaml:"fill"`
	SVG         SVGConfig       `yaml:"svg"`
}

func (cfg HallowCircleConfig) validate() error {
	var errs []error

	if err := cfg.SVG.Validate(); err != nil {
		errs = append(errs, err)
	}

	if cfg.MaxRadius <= 0 {
		errs = append(errs, fmt.Errorf("invalid max radius:%f", cfg.MaxRadius))
	}

	if cfg.Sampling <= 0 {
		errs = append(errs, fmt.Errorf("sampling must be positive"))
	}

	if cfg.StrokeWidth <= 0 {
		errs = append(errs, fmt.Errorf("invalid stroke width: %f", cfg.StrokeWidth))
	}

	if err := cfg.Threshold.validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
