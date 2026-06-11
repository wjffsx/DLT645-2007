package dlt645

import (
	"bytes"
	"testing"
)

func TestBuildFrame_ParseFrame_RoundTrip(t *testing.T) {
	addr := "000000000001"
	control := byte(0x11)
	data := []byte{0x01, 0x02, 0x03, 0x04}

	frame := BuildFrame(addr, control, data)

	parsedAddr, parsedControl, parsedData, err := ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame returned error: %v", err)
	}

	if parsedAddr != addr {
		t.Errorf("address mismatch: got %q, want %q", parsedAddr, addr)
	}
	if parsedControl != control {
		t.Errorf("control mismatch: got 0x%02X, want 0x%02X", parsedControl, control)
	}
	if !bytes.Equal(parsedData, data) {
		t.Errorf("data mismatch: got %v, want %v", parsedData, data)
	}
}

func TestBuildFrame_ParseFrame_EmptyData(t *testing.T) {
	addr := "123456789012"
	control := byte(0x01)
	data := []byte{}

	frame := BuildFrame(addr, control, data)

	parsedAddr, _, parsedData, err := ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame returned error: %v", err)
	}

	if parsedAddr != addr {
		t.Errorf("address mismatch: got %q, want %q", parsedAddr, addr)
	}
	if !bytes.Equal(parsedData, data) {
		t.Errorf("data mismatch: got %v, want %v", parsedData, data)
	}
}

func TestParseFrameEnhanced_MasterFrame(t *testing.T) {
	addr := "000000000001"
	control := byte(0x01) // 读数据
	data := []byte{0x00, 0x00, 0x00, 0x00}

	frame := BuildFrame(addr, control, data)

	pf, err := ParseFrameEnhanced(frame)
	if err != nil {
		t.Fatalf("ParseFrameEnhanced returned error: %v", err)
	}

	if pf.Address != addr {
		t.Errorf("address mismatch: got %q, want %q", pf.Address, addr)
	}
	if pf.FrameType != FrameTypeReadData {
		t.Errorf("frame type mismatch: got 0x%02X, want 0x%02X", pf.FrameType, FrameTypeReadData)
	}
	if pf.IsResponse {
		t.Error("should not be a response frame")
	}
	if pf.HasError {
		t.Error("should not have error")
	}
	if !bytes.Equal(pf.DataField, data) {
		t.Errorf("data mismatch: got %v, want %v", pf.DataField, data)
	}
}

func TestParseFrameEnhanced_ResponseFrame(t *testing.T) {
	addr := "000000000001"
	control := byte(0x81) // 读数据正常响应
	data := []byte{0x01, 0x02}

	frame := BuildFrame(addr, control, data)

	pf, err := ParseFrameEnhanced(frame)
	if err != nil {
		t.Fatalf("ParseFrameEnhanced returned error: %v", err)
	}

	if !pf.IsResponse {
		t.Error("should be a response frame")
	}
	if pf.HasError {
		t.Error("should not have error")
	}
	if pf.FrameType != FrameTypeReadData {
		t.Errorf("frame type mismatch: got 0x%02X, want 0x%02X", pf.FrameType, FrameTypeReadData)
	}
}

func TestParseFrameEnhanced_ErrorResponse(t *testing.T) {
	addr := "000000000001"
	control := byte(0xD1) // 读数据异常响应
	data := []byte{0x03}  // 错误码: 密码错/未授权

	frame := BuildFrame(addr, control, data)

	pf, err := ParseFrameEnhanced(frame)
	if err != nil {
		t.Fatalf("ParseFrameEnhanced returned error: %v", err)
	}

	if !pf.IsResponse {
		t.Error("should be a response frame")
	}
	if !pf.HasError {
		t.Error("should have error")
	}
	if pf.ErrorCode != 0x03 {
		t.Errorf("error code mismatch: got 0x%02X, want 0x03", pf.ErrorCode)
	}
}

func TestParseFrameEnhanced_MoreFrames(t *testing.T) {
	addr := "000000000001"
	control := byte(0xA1) // 读数据正常响应(有后续帧, D5=1)
	data := []byte{0x01}

	frame := BuildFrame(addr, control, data)

	pf, err := ParseFrameEnhanced(frame)
	if err != nil {
		t.Fatalf("ParseFrameEnhanced returned error: %v", err)
	}

	if !pf.HasMore {
		t.Error("should have more frames")
	}
}

func TestAddressToBCD_BCDToAddress(t *testing.T) {
	tests := []struct {
		addr string
	}{
		{"000000000001"},
		{"123456789012"},
		{"999999999999"},
		{"000000000000"},
	}

	for _, tc := range tests {
		bcd, err := AddressToBCD(tc.addr)
		if err != nil {
			t.Errorf("AddressToBCD(%q) returned error: %v", tc.addr, err)
			continue
		}
		result := BCDToAddress(bcd)
		if result != tc.addr {
			t.Errorf("round-trip mismatch: got %q, want %q", result, tc.addr)
		}
	}
}

func TestAddressToBCD_InvalidInput(t *testing.T) {
	tests := []struct {
		addr string
	}{
		{"12345"},         // too short
		{"1234567890123"}, // too long
		{"ABCDEFGHIJKL"},  // non-digit
		{"12345678901A"},  // partial non-digit
	}

	for _, tc := range tests {
		_, err := AddressToBCD(tc.addr)
		if err == nil {
			t.Errorf("AddressToBCD(%q) expected error, got nil", tc.addr)
		}
	}
}

func TestBCDToAddress_InvalidLength(t *testing.T) {
	result := BCDToAddress([]byte{0x01, 0x02, 0x03})
	if result != "" {
		t.Errorf("BCDToAddress with wrong length should return empty string, got %q", result)
	}
}

func TestCalculateChecksum(t *testing.T) {
	tests := []struct {
		data []byte
		want byte
	}{
		{[]byte{0x68}, 0x68},
		{[]byte{0x68, 0x01}, 0x69},
		{[]byte{0xFF, 0x01}, 0x00}, // overflow wraps
		{[]byte{}, 0x00},
	}

	for _, tc := range tests {
		got := CalculateChecksum(tc.data)
		if got != tc.want {
			t.Errorf("CalculateChecksum(%v) = 0x%02X, want 0x%02X", tc.data, got, tc.want)
		}
	}
}

func TestEncryptDecryptData(t *testing.T) {
	tests := [][]byte{
		{},
		{0x00},
		{0x01, 0x02, 0x03},
		{0xFF, 0xFE, 0xFD},
		{0x33, 0x66, 0x99},
	}

	for _, data := range tests {
		encrypted := EncryptData(data)
		decrypted := DecryptData(encrypted)
		if !bytes.Equal(decrypted, data) {
			t.Errorf("encrypt/decrypt round-trip failed: got %v, want %v", decrypted, data)
		}
	}
}

func TestEncryptData_Adds0x33(t *testing.T) {
	data := []byte{0x00, 0x01, 0x02}
	encrypted := EncryptData(data)
	expected := []byte{0x33, 0x34, 0x35}
	if !bytes.Equal(encrypted, expected) {
		t.Errorf("EncryptData = %v, want %v", encrypted, expected)
	}
}

func TestDecryptData_Subtracts0x33(t *testing.T) {
	data := []byte{0x33, 0x34, 0x35}
	decrypted := DecryptData(data)
	expected := []byte{0x00, 0x01, 0x02}
	if !bytes.Equal(decrypted, expected) {
		t.Errorf("DecryptData = %v, want %v", decrypted, expected)
	}
}

func TestParseFrame_TooShort(t *testing.T) {
	_, _, _, err := ParseFrame([]byte{0x68, 0x01, 0x02})
	if err != ErrFrameTooShort {
		t.Errorf("expected ErrFrameTooShort, got %v", err)
	}
}

func TestParseFrame_InvalidStartByte(t *testing.T) {
	data := make([]byte, 12)
	data[0] = 0x00 // wrong start
	_, _, _, err := ParseFrame(data)
	if err != ErrInvalidFrameStart {
		t.Errorf("expected ErrInvalidFrameStart, got %v", err)
	}
}

func TestParseFrame_InvalidSecondStartByte(t *testing.T) {
	data := make([]byte, 12)
	data[0] = FrameStart
	data[7] = 0x00 // wrong second start
	_, _, _, err := ParseFrame(data)
	if err != ErrInvalidFrameStart {
		t.Errorf("expected ErrInvalidFrameStart, got %v", err)
	}
}

func TestParseFrame_InvalidChecksum(t *testing.T) {
	frame := BuildFrame("000000000001", 0x01, []byte{0x01})
	frame[len(frame)-2] ^= 0xFF // corrupt checksum
	_, _, _, err := ParseFrame(frame)
	if err != ErrInvalidChecksum {
		t.Errorf("expected ErrInvalidChecksum, got %v", err)
	}
}

func TestParseFrame_InvalidEndByte(t *testing.T) {
	frame := BuildFrame("000000000001", 0x01, []byte{0x01})
	frame[len(frame)-1] = 0x00 // corrupt end byte
	_, _, _, err := ParseFrame(frame)
	if err != ErrInvalidFrameEnd {
		t.Errorf("expected ErrInvalidFrameEnd, got %v", err)
	}
}

func TestValidateAddress(t *testing.T) {
	if err := ValidateAddress("000000000001"); err != nil {
		t.Errorf("valid address returned error: %v", err)
	}
	if err := ValidateAddress("12345"); err == nil {
		t.Error("short address should return error")
	}
	if err := ValidateAddress("12345678901A"); err == nil {
		t.Error("non-digit address should return error")
	}
}

func TestWildcardAddress(t *testing.T) {
	if len(WildcardAddress) != 12 {
		t.Errorf("WildcardAddress length = %d, want 12", len(WildcardAddress))
	}
}
