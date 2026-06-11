package dlt645

import "fmt"

// WildcardAddress is the broadcast/wildcard address for DL/T 645-2007 protocol.
const WildcardAddress = "AAAAAAAAAAAA"

// AddressToBCD converts a 12-digit address string to 6-byte BCD encoding (little-endian).
//
// The address string format is D11D10D9D8D7D6D5D4D3D2D1D0.
// The BCD encoding is: Addr0=D1D0, Addr1=D3D2, ..., Addr5=D11D10.
func AddressToBCD(addr string) ([]byte, error) {
	if err := ValidateAddress(addr); err != nil {
		return nil, err
	}

	bcd := make([]byte, 6)
	for i := 0; i < 6; i++ {
		highDigit := addr[11-2*i]
		lowDigit := addr[11-2*i-1]
		bcd[i] = ((highDigit - '0') << 4) | (lowDigit - '0')
	}

	return bcd, nil
}

// BCDToAddress converts 6-byte BCD encoding (little-endian) to a 12-digit address string.
func BCDToAddress(bcd []byte) string {
	if len(bcd) != 6 {
		return ""
	}

	result := make([]byte, 12)
	for i := 0; i < 6; i++ {
		highDigit := (bcd[i] >> 4) & 0x0F
		lowDigit := bcd[i] & 0x0F
		result[11-2*i] = highDigit + '0'
		result[11-2*i-1] = lowDigit + '0'
	}

	return string(result)
}

// ValidateAddress checks whether addr is a valid 12-digit address string.
func ValidateAddress(addr string) error {
	if len(addr) != 12 {
		return fmt.Errorf("%w: expected 12 digits, got %d", ErrInvalidAddress, len(addr))
	}
	for _, c := range addr {
		if c < '0' || c > '9' {
			return fmt.Errorf("%w: contains non-digit character", ErrInvalidAddress)
		}
	}
	return nil
}
