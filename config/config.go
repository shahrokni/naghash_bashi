package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

var cfg *Config

func defaultConfig() Config {
	threshold := ThresholdConfig{
		Dark:  0,
		Light: 255,
	}
	return Config{
		Conversion: ConversionConfig{
			ASCII: ASCIIConfig{
				Threshold: threshold,
			},
			HallowCircle: HallowCircleConfig{
				Threshold: threshold,
			},
			Trigonometry: TrigonometryConfig{
				Threshold: threshold,
			},
			Polygon: PolygonConfig{
				Threshold: threshold,
			},
		},
	}
}

func Load() (*Config, error) {
	const path = "./config.yaml"
	file, err := os.Open(path)

	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	loaded := defaultConfig()
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	if err := decoder.Decode(&loaded); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	cfg = &loaded
	return cfg, nil
}

// should be used for log generation after conversion only
func GetConversionConfig(method Method) map[Method]any {
	switch method {
	case ASCII:
		return map[Method]any{
			method: cfg.Conversion.ASCII,
		}
	case HallowCircle:
		return map[Method]any{
			method: cfg.Conversion.HallowCircle,
		}
	case Trigonometry:
		return map[Method]any{
			method: cfg.Conversion.Trigonometry,
		}
	case Polygon:
		return map[Method]any{
			method: cfg.Conversion.Polygon,
		}
	default:
		return nil
	}
}

func Get() Config {
	return *cfg
}

func (cfg *Config) Validate(method Method) error {
	switch method {
	case ASCII:
		return cfg.Conversion.ASCII.validate()
	case HallowCircle:
		return cfg.Conversion.HallowCircle.validate()
	case Trigonometry:
		return cfg.Conversion.Trigonometry.validate()
	case Polygon:
		return cfg.Conversion.Polygon.validate()
	default:
		return fmt.Errorf("unsupported method: %s", method)
	}
}
