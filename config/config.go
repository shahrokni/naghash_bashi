package config

import (
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Method string

const (
	ASCII  Method = "ASCII"
	Circle Method = "Circle"
)

var cfg *Config

type Size struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

type SVG struct {
	Size Size `yaml:"size"`
}

type ASCIIConfig struct {
	Sampling   int    `yaml:"sampling"`
	Characters string `yaml:"characters"`
	FontSize   int    `yaml:"fontSize"`
	FontFamily string `yaml:"fontFamily"`
	Invert     bool   `yaml:"invert"`
	SVG        SVG    `yaml:"svg"`
}

type ConversionConfig struct {
	ASCII ASCIIConfig `yaml:ascii`
}

type Config struct {
	Conversion ConversionConfig `yaml:"conversion"`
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

func (c ASCIIConfig) validate() error {
	var errs []error
	if c.FontSize <= 0 || c.FontSize > 10 {
		errs = append(errs, fmt.Errorf("font size must be between 1 and 10"))
	}

	if c.Sampling <= 0 {
		errs = append(errs, fmt.Errorf("sampling must be positive"))
	}

	if len(c.Characters) == 0 {
		errs = append(errs, fmt.Errorf("characters must not be empty"))
	}

	if c.SVG.Size.Height > 100 || c.SVG.Size.Height <= 0 {
		errs = append(errs, fmt.Errorf("svg height should be between 1 and 100"))
	}

	if c.SVG.Size.Width > 100 || c.SVG.Size.Width <= 0 {
		errs = append(errs, fmt.Errorf("svg width should be between 1 and 100"))
	}

	return errors.Join(errs...)
}

func (cfg *Config) Validate(method Method) error {
	switch method {
	case ASCII:
		return cfg.Conversion.ASCII.validate()
	default:
		return fmt.Errorf("unsupported method: %s", method)
	}
}
