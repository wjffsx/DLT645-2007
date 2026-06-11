package encoding

import (
	"math"
	"testing"
)

func TestDecodeBCD(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  float64
	}{
		{"empty", []byte{}, 0},
		{"single byte 0x34", []byte{0x34}, 34},
		{"two bytes 0x34 0x12", []byte{0x34, 0x12}, 1234},
		{"0x00", []byte{0x00}, 0},
		{"0x99", []byte{0x99}, 99},
		{"0x01 0x00", []byte{0x01, 0x00}, 1},
		{"0x56 0x78 0x90", []byte{0x56, 0x78, 0x90}, 907856},
		{"invalid nibble skipped", []byte{0x3A}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeBCD(tt.input)
			if math.Abs(got-tt.want) > 0.0001 {
				t.Errorf("DecodeBCD(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestEncodeBCD(t *testing.T) {
	tests := []struct {
		name  string
		value int
		bytes int
		want  []byte
	}{
		{"zero bytes", 1234, 0, []byte{}},
		{"negative becomes positive", -1234, 2, []byte{0x34, 0x12}},
		{"1234 in 2 bytes", 1234, 2, []byte{0x34, 0x12}},
		{"0 in 2 bytes", 0, 2, []byte{0x00, 0x00}},
		{"1 in 1 byte", 1, 1, []byte{0x01}},
		{"99 in 1 byte", 99, 1, []byte{0x99}},
		{"123456 in 3 bytes", 123456, 3, []byte{0x56, 0x34, 0x12}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EncodeBCD(tt.value, tt.bytes)
			if len(got) != len(tt.want) {
				t.Errorf("EncodeBCD(%d, %d) length = %d, want %d", tt.value, tt.bytes, len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("EncodeBCD(%d, %d) = %v, want %v", tt.value, tt.bytes, got, tt.want)
					return
				}
			}
		})
	}
}

func TestEncodeBCDRoundTrip(t *testing.T) {
	values := []int{0, 1, 99, 1234, 9999, 123456}
	for _, v := range values {
		bcd := EncodeBCD(v, 4)
		decoded := DecodeBCD(bcd)
		if int(decoded) != v {
			t.Errorf("round-trip: EncodeBCD(%d) -> DecodeBCD = %v, want %d", v, decoded, v)
		}
	}
}

func TestValidateBCD(t *testing.T) {
	tests := []struct {
		input byte
		want  bool
	}{
		{0x00, true},
		{0x99, true},
		{0x34, true},
		{0x0A, false},
		{0xA0, false},
		{0xFF, false},
	}

	for _, tt := range tests {
		got := ValidateBCD(tt.input)
		if got != tt.want {
			t.Errorf("ValidateBCD(0x%02X) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestValidateBCDBytes(t *testing.T) {
	valid, idx := ValidateBCDBytes([]byte{0x12, 0x34, 0x56})
	if !valid || idx != -1 {
		t.Errorf("ValidateBCDBytes(valid data) = %v, %d, want true, -1", valid, idx)
	}

	valid, idx = ValidateBCDBytes([]byte{0x12, 0xA3, 0x56})
	if valid || idx != 1 {
		t.Errorf("ValidateBCDBytes(invalid data) = %v, %d, want false, 1", valid, idx)
	}

	valid, idx = ValidateBCDBytes([]byte{})
	if !valid || idx != -1 {
		t.Errorf("ValidateBCDBytes(empty) = %v, %d, want true, -1", valid, idx)
	}
}
