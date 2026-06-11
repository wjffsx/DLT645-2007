package dlt645

import (
	"errors"
	"fmt"
)

// Protocol error definitions.
var (
	ErrInvalidFrameFormat = errors.New("dlt645: invalid frame format")
	ErrInvalidFrameStart  = errors.New("dlt645: invalid frame start byte")
	ErrInvalidFrameEnd    = errors.New("dlt645: invalid frame end byte")
	ErrInvalidAddress     = errors.New("dlt645: invalid address format")
	ErrInvalidChecksum    = errors.New("dlt645: checksum verification failed")
	ErrInvalidDataLength  = errors.New("dlt645: invalid data length")
	ErrFrameTooShort      = errors.New("dlt645: frame too short")
	ErrInvalidDI          = errors.New("dlt645: invalid data identifier")
	ErrInvalidDILength    = errors.New("dlt645: invalid data identifier length, must be 8 characters")
	ErrInvalidHexChar     = errors.New("dlt645: invalid hexadecimal character")
	ErrNotConnected       = errors.New("dlt645: not connected")
	ErrTimeout            = errors.New("dlt645: communication timeout")
	ErrMeterError         = errors.New("dlt645: meter returned error")
)

// ErrorResponse represents an error response from a meter.
type ErrorResponse struct {
	ErrorCode byte
	Message   string
}

// errorCodes maps meter error codes to their descriptions.
var errorCodes = map[byte]string{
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

// ParseErrorResponse parses the data field of an error response and returns an ErrorResponse.
// The first byte of the decrypted data field is the error code.
func ParseErrorResponse(data []byte) *ErrorResponse {
	if len(data) == 0 {
		return &ErrorResponse{ErrorCode: 0, Message: "unknown error"}
	}
	code := data[0]
	msg, ok := errorCodes[code]
	if !ok {
		msg = fmt.Sprintf("未知错误(0x%02X)", code)
	}
	return &ErrorResponse{ErrorCode: code, Message: msg}
}

// LookupErrorCode returns the description for a meter error code.
func LookupErrorCode(code byte) (string, bool) {
	msg, ok := errorCodes[code]
	return msg, ok
}

// NewMeterError creates a new error for the given meter error code.
func NewMeterError(errCode byte) error {
	msg, ok := errorCodes[errCode]
	if !ok {
		msg = fmt.Sprintf("未知错误(0x%02X)", errCode)
	}
	return fmt.Errorf("%w: %s", ErrMeterError, msg)
}
