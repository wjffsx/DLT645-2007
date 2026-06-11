package dlt645

// FrameType represents the function code type in the DL/T 645-2007 control byte.
type FrameType byte

// Frame type constants (D4~D0 of control code for master frames).
const (
	FrameTypeReadData          FrameType = 0x01 // 读数据
	FrameTypeReadSubsequent    FrameType = 0x02 // 读后续数据
	FrameTypeReadAddress       FrameType = 0x03 // 读通信地址
	FrameTypeWriteData         FrameType = 0x04 // 写数据
	FrameTypeFreeze            FrameType = 0x06 // 冻结命令
	FrameTypeChangeBaudRate    FrameType = 0x07 // 更改通信速率
	FrameTypeBroadcastTime     FrameType = 0x08 // 广播校时
	FrameTypeReadBlock         FrameType = 0x09 // 读后续帧数据
	FrameTypeWriteAddress      FrameType = 0x0A // 写通信地址
	FrameTypeWriteFreezePeriod FrameType = 0x0B // 写冻结周期
	FrameTypeWriteDemandClear  FrameType = 0x0C // 写需量清零时间
	FrameTypeWriteEventClear   FrameType = 0x0D // 写事件清零
	FrameTypeWriteProfileStart FrameType = 0x0E // 写负荷记录起始时间
)

// ControlCode holds metadata for a DL/T 645-2007 control code.
type ControlCode struct {
	Code byte
	Name string
}

// controlCodes maps master function codes to their ControlCode definitions.
var controlCodes = map[byte]ControlCode{
	0x01: {Code: 0x01, Name: "读数据"},
	0x02: {Code: 0x02, Name: "读后续数据"},
	0x03: {Code: 0x03, Name: "读通信地址"},
	0x04: {Code: 0x04, Name: "写数据"},
	0x06: {Code: 0x06, Name: "冻结命令"},
	0x07: {Code: 0x07, Name: "更改通信速率"},
	0x08: {Code: 0x08, Name: "广播校时"},
	0x09: {Code: 0x09, Name: "读后续帧数据"},
	0x0A: {Code: 0x0A, Name: "写通信地址"},
	0x0B: {Code: 0x0B, Name: "写冻结周期"},
	0x0C: {Code: 0x0C, Name: "写需量清零时间"},
	0x0D: {Code: 0x0D, Name: "写事件清零"},
	0x0E: {Code: 0x0E, Name: "写负荷记录起始时间"},
}

// IsResponse returns true if the D7 bit of control is set (response from slave).
func IsResponse(control byte) bool {
	return control&0x80 != 0
}

// IsError returns true if the D6 bit of control is set (error response).
func IsError(control byte) bool {
	return control&0x40 != 0
}

// HasMoreFrames returns true if the D5 bit of control is set (more frames follow).
func HasMoreFrames(control byte) bool {
	return control&0x20 != 0
}

// GetFunctionCode extracts the function code from D4~D0 of the control byte.
func GetFunctionCode(control byte) byte {
	return control & 0x1F
}

// LookupControlCode returns the ControlCode definition for a given function code.
func LookupControlCode(code byte) (ControlCode, bool) {
	cc, ok := controlCodes[code]
	return cc, ok
}

// BuildResponseControl constructs a response control byte from the request control code.
func BuildResponseControl(reqControl byte, hasMore bool, hasError bool) byte {
	resp := reqControl | 0x80 // Set D7 for response
	if hasMore {
		resp |= 0x20 // Set D5
	}
	if hasError {
		resp |= 0x40 // Set D6
	}
	return resp
}
