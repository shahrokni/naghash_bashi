package trigonometry

import (
	"naghash_bashi/config"
	"testing"
)

func TestGrayToWave(t *testing.T) {
	tests := []struct {
		name       string
		gray       uint8
		threshold  config.ThresholdConfig
		amx        float64
		waveLength float64
		invert     bool
		expected   WaveParams
	}{
		{
			"should not draw when gray is greater than threshold",
			254,
			config.ThresholdConfig{
				Dark:  0,
				Light: 253,
			},
			4.0,
			4.0,
			false,
			WaveParams{},
		},
		{
			"should not draw when gray is less than threshold",
			9,
			config.ThresholdConfig{
				Dark:  10,
				Light: 253,
			},
			4.0,
			4.0,
			true,
			WaveParams{},
		},
		{
			"amp: 1.952 and wl:1.952 should be calculated by dark intensity",
			128,
			config.ThresholdConfig{
				Dark:  0,
				Light: 255,
			},
			4.0,
			4.0,
			false,
			WaveParams{
				true,
				1.952,
				1.952,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := grayToWave(tt.gray, &tt.threshold, &tt.amx, &tt.waveLength, &tt.invert)
			if result.Draw != tt.expected.Draw {
				t.Errorf("expected Draw %v, got %v", tt.expected.Draw, result.Draw)
			}
			if result.Amplitude != tt.expected.Amplitude {
				t.Errorf("expected amplitude %v, got %v", tt.expected.Amplitude, result.Amplitude)
			}
			if result.WaveLength != tt.expected.WaveLength {
				t.Errorf("expected wave-length %v, got %v", tt.expected.WaveLength, result.WaveLength)
			}

		})
	}
}
