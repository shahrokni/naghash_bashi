package config

import (
	"errors"
	"fmt"
)

type PolygonConfig struct {
	Sampling    Sampling        `yaml:"sampling"`
	Threshold   ThresholdConfig `yaml:"threshold"`
	StrokeWidth StrokeWidth     `yaml:"stroke-width"`
	Invert      bool            `yaml:"invert"`
	Fill        bool            `yaml:"fill"`
	SVG         SVGConfig       `yaml:"svg"`
	Vertices    uint8           `yaml:"vertices"`
}

func (cfg PolygonConfig) validate() error {
	var errs []error

	if cfg.Vertices < 3 || cfg.Vertices > 5 {
		errs = append(errs, fmt.Errorf("unsupported polygon with %d", cfg.Vertices))
	}

	if err := cfg.Sampling.Validate(); err != nil {
		errs = append(errs, err)
	}

	if err := cfg.StrokeWidth.Validate(); err != nil {
		errs = append(errs, err)
	}

	if err := cfg.Threshold.validate(); err != nil {
		errs = append(errs, err)
	}

	if err := cfg.SVG.Validate(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
