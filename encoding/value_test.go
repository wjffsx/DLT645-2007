package encoding

import (
	"math"
	"testing"
)

func TestParseValue(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		decimals int
		want     float64
	}{
		{"empty", []byte{}, 0, 0},
		{"positive no decimals", []byte{0x34, 0x12}, 0, 1234},
		{"positive 2 decimals", []byte{0x34, 0x12}, 2, 12.34},
		{"positive 4 decimals", []byte{0x56, 0x78, 0x12}, 4, 12.7856},
		{"negative 2 decimals", []byte{0x34, 0x92}, 2, -12.34},
		{"zero", []byte{0x00}, 0, 0},
		{"zero with decimals", []byte{0x00, 0x00}, 2, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseValue(tt.data, tt.decimals)
			if math.Abs(got-tt.want) > 0.0001 {
				t.Errorf("ParseValue(%v, %d) = %v, want %v", tt.data, tt.decimals, got, tt.want)
			}
		})
	}
}
