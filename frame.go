package dlt645

import "time"

// DL/T 645-2007 protocol frame constants.
const (
	FrameStart = 0x68 // Frame start byte
	FrameEnd   = 0x16 // Frame end byte
	AddrLength = 6    // Address field length in bytes (BCD encoded)
)

// ParsedFrame holds the fully parsed result of a DL/T 645-2007 frame.
type ParsedFrame struct {
	Address    string
	Control    byte
	FrameType  FrameType
	IsResponse bool
	HasError   bool
	HasMore    bool
	DataField  []byte
	ErrorCode  byte
}

// BuildFrame assembles a complete DL/T 645-2007 frame.
//
// Frame format: 0x68 + Address(6 bytes) + 0x68 + Control + Length + Data(encrypted) + Checksum + 0x16
func BuildFrame(addr string, control byte, data []byte) []byte {
	var addrBCD []byte
	if addr == WildcardAddress {
		addrBCD = []byte{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}
	} else {
		addrBCD, _ = AddressToBCD(addr)
	}
	encryptedData := EncryptData(data)
	dataLen := byte(len(encryptedData))

	frame := make([]byte, 0, 12+len(encryptedData)+2)
	frame = append(frame, FrameStart)
	frame = append(frame, addrBCD...)
	frame = append(frame, FrameStart)
	frame = append(frame, control)
	frame = append(frame, dataLen)
	frame = append(frame, encryptedData...)

	checksum := CalculateChecksum(frame)
	frame = append(frame, checksum)
	frame = append(frame, FrameEnd)

	return frame
}

// ParseFrame parses a DL/T 645-2007 response frame and returns the address, control byte,
// decrypted data field, and any error. This function is backward compatible.
func ParseFrame(data []byte) (string, byte, []byte, error) {
	if len(data) < 12 {
		return "", 0, nil, ErrFrameTooShort
	}

	if data[0] != FrameStart {
		return "", 0, nil, ErrInvalidFrameStart
	}

	if data[7] != FrameStart {
		return "", 0, nil, ErrInvalidFrameStart
	}

	addrBCD := data[1:7]
	addr := BCDToAddress(addrBCD)
	control := data[8]
	dataLen := int(data[9])

	expectedLen := 12 + dataLen
	if len(data) < expectedLen {
		return "", 0, nil, ErrInvalidDataLength
	}

	encryptedData := data[10 : 10+dataLen]

	if data[10+dataLen+1] != FrameEnd {
		return "", 0, nil, ErrInvalidFrameEnd
	}

	expectedChecksum := CalculateChecksum(data[:10+dataLen])
	actualChecksum := data[10+dataLen]
	if expectedChecksum != actualChecksum {
		return "", 0, nil, ErrInvalidChecksum
	}

	dataField := DecryptData(encryptedData)

	return addr, control, dataField, nil
}

// ParseFrameEnhanced parses a DL/T 645-2007 frame and returns a ParsedFrame with
// detailed frame type, response, and error information.
func ParseFrameEnhanced(data []byte) (*ParsedFrame, error) {
	addr, control, dataField, err := ParseFrame(data)
	if err != nil {
		return nil, err
	}

	pf := &ParsedFrame{
		Address:    addr,
		Control:    control,
		FrameType:  FrameType(GetFunctionCode(control)),
		IsResponse: IsResponse(control),
		HasError:   IsError(control),
		HasMore:    HasMoreFrames(control),
		DataField:  dataField,
	}

	if pf.HasError && len(dataField) > 0 {
		pf.ErrorCode = dataField[0]
	}

	return pf, nil
}

// CalculateChecksum computes the checksum byte by summing all bytes modulo 256.
func CalculateChecksum(data []byte) byte {
	var sum byte
	for _, b := range data {
		sum += b
	}
	return sum
}

// EncryptData encrypts the data field by adding 0x33 to each byte.
func EncryptData(data []byte) []byte {
	result := make([]byte, len(data))
	for i, d := range data {
		result[i] = d + 0x33
	}
	return result
}

// DecryptData decrypts the data field by subtracting 0x33 from each byte.
func DecryptData(data []byte) []byte {
	result := make([]byte, len(data))
	for i, d := range data {
		result[i] = d - 0x33
	}
	return result
}

// formatBroadcastTime encodes time.Time to 6-byte BCD: ssmmHHddMMYY.
// This is the time format used in broadcast time sync (control code 0x08).
func formatBroadcastTime(t time.Time) []byte {
	return []byte{
		encodeBCD(t.Second(), 1)[0],
		encodeBCD(t.Minute(), 1)[0],
		encodeBCD(t.Hour(), 1)[0],
		encodeBCD(t.Day(), 1)[0],
		encodeBCD(int(t.Month()), 1)[0],
		encodeBCD(t.Year()%100, 1)[0],
	}
}

// encodeBCD encodes a decimal integer value to BCD bytes (big-endian).
// bytes parameter specifies output length. If value is negative, it is
// made positive before encoding.
func encodeBCD(value int, bytes int) []byte {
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
