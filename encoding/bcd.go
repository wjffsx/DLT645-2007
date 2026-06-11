package encoding

// Precomputed lookup table for BCD byte to integer value.
// bcdLookup[b] = (high_nibble * 10 + low_nibble) for valid BCD, -1 for invalid.
var bcdLookup = func() [256]int {
	var table [256]int
	for i := 0; i < 256; i++ {
		high := (byte(i) >> 4) & 0x0F
		low := byte(i) & 0x0F
		if high <= 9 && low <= 9 {
			table[i] = int(high)*10 + int(low)
		} else {
			table[i] = -1
		}
	}
	return table
}()

// DecodeBCD decodes a BCD-encoded byte slice to a decimal value using
// a precomputed lookup table for zero-allocation parsing.
// DLT645 uses little-endian BCD: low byte first.
// Each byte has high nibble = tens digit, low nibble = units digit.
// Example: []byte{0x34, 0x12} -> 1234
func DecodeBCD(bcd []byte) float64 {
	if len(bcd) == 0 {
		return 0
	}

	var result float64
	multiplier := 1.0

	for i := 0; i < len(bcd); i++ {
		v := bcdLookup[bcd[i]]
		if v < 0 {
			continue
		}
		low := v % 10
		high := v / 10

		result += float64(low) * multiplier
		multiplier *= 10
		result += float64(high) * multiplier
		multiplier *= 10
	}

	return result
}

// DecodeBCDInt is an integer variant of DecodeBCD for zero-decimal cases.
// Returns the integer value directly without float64 conversion.
func DecodeBCDInt(bcd []byte) int64 {
	if len(bcd) == 0 {
		return 0
	}

	var result int64
	multiplier := int64(1)

	for i := 0; i < len(bcd); i++ {
		v := bcdLookup[bcd[i]]
		if v < 0 {
			continue
		}
		low := v % 10
		high := v / 10

		result += int64(low) * multiplier
		multiplier *= 10
		result += int64(high) * multiplier
		multiplier *= 10
	}

	return result
}

// EncodeBCD encodes a decimal integer value to BCD bytes.
// bytes parameter specifies output length.
// Little-endian: low byte first.
func EncodeBCD(value int, bytes int) []byte {
	if bytes <= 0 {
		return []byte{}
	}

	if value < 0 {
		value = -value
	}

	result := make([]byte, bytes)
	remainder := value

	for i := 0; i < bytes && remainder > 0; i++ {
		low := remainder % 10
		remainder /= 10
		high := remainder % 10
		remainder /= 10
		result[i] = byte((high << 4) | low)
	}

	return result
}

// ValidateBCD checks if a byte is valid BCD (both nibbles 0-9)
func ValidateBCD(b byte) bool {
	return bcdLookup[b] >= 0
}

// ValidateBCDBytes checks if all bytes are valid BCD.
// Returns (true, -1) if all valid, or (false, index) of first invalid byte.
func ValidateBCDBytes(data []byte) (bool, int) {
	for i, b := range data {
		if !ValidateBCD(b) {
			return false, i
		}
	}
	return true, -1
}
