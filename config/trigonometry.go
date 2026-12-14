package config

import (
	"errors"
	"fmt"
)

type TrigonometryConfig struct {
	Sampling     Sampling        `yaml:"sampling"`
	StrokeWidth  StrokeWidth     `yaml:"stroke-width"`
	Function     string          `yaml:"fn"`
	MaxAmplitude float64         `yaml:"max-amplitude"`
	WaveLength   float64         `yaml:"wave-length"`
	Step         float64         `yaml:"step"`
	Threshold    ThresholdConfig `yaml:"threshold"`
	Invert       bool            `yaml:"invert"`
	SVG          SVGConfig       `yaml:"svg"`
}

func (cfg TrigonometryConfig) validate() error {
	var errs []error

	if err := cfg.SVG.Validate(); err != nil {
		errs = append(errs, err)
	}

	if cfg.Function != "sin" {
		errs = append(errs, fmt.Errorf("invalid %s function ", cfg.Function))
	}

	if cfg.MaxAmplitude <= 0 {
		errs = append(errs, fmt.Errorf("invalid max-amplitude %f", cfg.MaxAmplitude))
	}

	if cfg.WaveLength <= 0 {
		errs = append(errs, fmt.Errorf("invalid max-amplitude %f", cfg.WaveLength))
	}

	if cfg.Step <= 0 {
		errs = append(errs, fmt.Errorf("invalid step %f", cfg.Step))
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

	return errors.Join(errs...)
}
