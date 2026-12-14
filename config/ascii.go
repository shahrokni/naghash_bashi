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

	if err := c.Threshold.validate(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
