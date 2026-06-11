package encoding

import "math"

// ParseValue parses a BCD-encoded byte slice to a float64 value.
//
// The data is in little-endian BCD format with optional sign bit in the
// most significant bit of the last byte (bit 7).
// decimals specifies the number of decimal places to shift.
func ParseValue(data []byte, decimals int) float64 {
	if len(data) == 0 {
		return 0
	}

	isNegative := (data[len(data)-1] & 0x80) != 0

	buf := make([]byte, len(data))
	copy(buf, data)

	if isNegative {
		buf[len(buf)-1] &^= 0x80
	}

	var value float64
	if decimals == 0 {
		value = float64(DecodeBCDInt(buf))
	} else {
		value = DecodeBCD(buf)
		if decimals > 0 {
			value = value / math.Pow10(decimals)
		}
	}

	if isNegative {
		value = -value
	}

	return value
}
