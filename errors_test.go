package dlt645

import (
	"errors"
	"testing"
)

func TestErrorDefinitions(t *testing.T) {
	errs := []error{
		ErrInvalidFrameFormat,
		ErrInvalidFrameStart,
		ErrInvalidFrameEnd,
		ErrInvalidAddress,
		ErrInvalidChecksum,
		ErrInvalidDataLength,
		ErrFrameTooShort,
		ErrInvalidDI,
		ErrInvalidDILength,
		ErrInvalidHexChar,
		ErrNotConnected,
		ErrTimeout,
		ErrMeterError,
	}

	for _, err := range errs {
		if err == nil {
			t.Error("error should not be nil")
		}
		if err.Error() == "" {
			t.Error("error message should not be empty")
		}
	}
}

func TestErrorCodes(t *testing.T) {
	expected := map[byte]string{
		0x01: "其他错误",
		0x02: "无请求数据",
		0x03: "密码错/未授权",
		0x04: "通信速率不能更改",
		0x05: "超出使用次数",
		0x06: "超出使用时间",
		0x07: "费率数超",
		0x08: "编程禁止状态",
		0x09: "数据标识无效",
		0x0A: "通信速率不能更改",
		0x0B: "无请求后续帧",
	}

	for code, msg := range expected {
		got, ok := LookupErrorCode(code)
		if !ok {
			t.Errorf("LookupErrorCode missing code 0x%02X", code)
			continue
		}
		if got != msg {
			t.Errorf("LookupErrorCode(0x%02X) = %q, want %q", code, got, msg)
		}
	}
}

func TestParseErrorResponse(t *testing.T) {
	tests := []struct {
		data     []byte
		wantCode byte
		wantMsg  string
	}{
		{[]byte{0x01}, 0x01, "其他错误"},
		{[]byte{0x03}, 0x03, "密码错/未授权"},
		{[]byte{0x09}, 0x09, "数据标识无效"},
		{[]byte{0xFF}, 0xFF, ""}, // unknown code, just check it doesn't crash
		{[]byte{}, 0x00, "unknown error"},
	}

	for _, tc := range tests {
		resp := ParseErrorResponse(tc.data)
		if resp.ErrorCode != tc.wantCode {
			t.Errorf("ErrorCode = 0x%02X, want 0x%02X", resp.ErrorCode, tc.wantCode)
		}
		if tc.wantMsg != "" && resp.Message != tc.wantMsg {
			t.Errorf("Message = %q, want %q", resp.Message, tc.wantMsg)
		}
	}
}

func TestNewMeterError(t *testing.T) {
	err := NewMeterError(0x03)
	if err == nil {
		t.Fatal("NewMeterError should not return nil")
	}
	if !errors.Is(err, ErrMeterError) {
		t.Error("NewMeterError should wrap ErrMeterError")
	}
}

func TestNewMeterError_UnknownCode(t *testing.T) {
	err := NewMeterError(0xFF)
	if err == nil {
		t.Fatal("NewMeterError should not return nil")
	}
	if !errors.Is(err, ErrMeterError) {
		t.Error("NewMeterError should wrap ErrMeterError")
	}
}
