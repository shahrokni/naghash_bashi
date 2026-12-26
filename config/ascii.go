package config

import (
	"errors"
	"fmt"
)

type ASCIIConfig struct {
	Sampling   Sampling        `yaml:"sampling"`
	Characters string          `yaml:"characters"`
	Threshold  ThresholdConfig `yaml:"threshold"`
	FontSize   int             `yaml:"fontSize"`
	FontFamily string          `yaml:"fontFamily"`
	Invert     bool            `yaml:"invert"`
	SVG        SVGConfig       `yaml:"svg"`
}

func (cfg ASCIIConfig) validate() error {
	var errs []error

	if err := cfg.SVG.Validate(); err != nil {
		errs = append(errs, err)
	}

	if cfg.FontSize <= 0 || cfg.FontSize > 10 {
		errs = append(errs, fmt.Errorf("font size must be between 1 and 10"))
	}

	if cfg.Sampling <= 0 {
		errs = append(errs, fmt.Errorf("sampling must be positive"))
	}

	if len(cfg.Characters) == 0 {
		errs = append(errs, fmt.Errorf("characters must not be empty"))
	}

	if cfg.SVG.Size.Width > 100 || cfg.SVG.Size.Width <= 0 {
		errs = append(errs, fmt.Errorf("svg width should be between 1 and 100"))
	}

	if err := cfg.Threshold.validate(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
