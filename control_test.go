package dlt645

import "testing"

func TestIsResponse(t *testing.T) {
	tests := []struct {
		control byte
		want    bool
	}{
		{0x01, false}, // master frame
		{0x81, true},  // response (D7=1)
		{0xC1, true},  // response (D7=1)
		{0xA1, true},  // response with more (D7=1, D5=1)
		{0x00, false},
		{0x80, true},
	}

	for _, tc := range tests {
		got := IsResponse(tc.control)
		if got != tc.want {
			t.Errorf("IsResponse(0x%02X) = %v, want %v", tc.control, got, tc.want)
		}
	}
}

func TestIsError(t *testing.T) {
	tests := []struct {
		control byte
		want    bool
	}{
		{0x01, false},
		{0x81, false}, // response, no error (D6=0)
		{0xC1, true},  // error response (D6=1)
		{0x40, true},  // D6=1 only
		{0xA1, false}, // D7=1, D5=1, D6=0 → no error
	}

	for _, tc := range tests {
		got := IsError(tc.control)
		if got != tc.want {
			t.Errorf("IsError(0x%02X) = %v, want %v", tc.control, got, tc.want)
		}
	}
}

func TestHasMoreFrames(t *testing.T) {
	tests := []struct {
		control byte
		want    bool
	}{
		{0x01, false},
		{0x81, false}, // response, no more (D5=0)
		{0xA1, true},  // response with more (D5=1)
		{0xC1, false}, // error response, no more (D5=0)
		{0x20, true},  // D5=1 only
	}

	for _, tc := range tests {
		got := HasMoreFrames(tc.control)
		if got != tc.want {
			t.Errorf("HasMoreFrames(0x%02X) = %v, want %v", tc.control, got, tc.want)
		}
	}
}

func TestGetFunctionCode(t *testing.T) {
	tests := []struct {
		control byte
		want    byte
	}{
		{0x01, 0x01},
		{0x81, 0x01},
		{0xC1, 0x01},
		{0xA1, 0x01},
		{0x04, 0x04},
		{0x84, 0x04},
		{0x09, 0x09},
		{0x89, 0x09},
		{0x1F, 0x1F},
	}

	for _, tc := range tests {
		got := GetFunctionCode(tc.control)
		if got != tc.want {
			t.Errorf("GetFunctionCode(0x%02X) = 0x%02X, want 0x%02X", tc.control, got, tc.want)
		}
	}
}

func TestBuildResponseControl(t *testing.T) {
	tests := []struct {
		reqControl byte
		hasMore    bool
		hasError   bool
		want       byte
	}{
		{0x01, false, false, 0x81}, // 读数据正常响应
		{0x01, true, false, 0xA1},  // 读数据正常响应(有后续帧)
		{0x01, false, true, 0xC1},  // 读数据异常响应
		{0x01, true, true, 0xE1},   // 读数据异常响应(有后续帧)
		{0x04, false, false, 0x84}, // 写数据正常响应
		{0x04, false, true, 0xC4},  // 写数据异常响应
	}

	for _, tc := range tests {
		got := BuildResponseControl(tc.reqControl, tc.hasMore, tc.hasError)
		if got != tc.want {
			t.Errorf("BuildResponseControl(0x%02X, %v, %v) = 0x%02X, want 0x%02X",
				tc.reqControl, tc.hasMore, tc.hasError, got, tc.want)
		}
	}
}

func TestControlCodes(t *testing.T) {
	expected := map[byte]string{
		0x01: "读数据",
		0x02: "读后续数据",
		0x03: "读通信地址",
		0x04: "写数据",
		0x06: "冻结命令",
		0x07: "更改通信速率",
		0x08: "广播校时",
		0x09: "读后续帧数据",
		0x0A: "写通信地址",
		0x0B: "写冻结周期",
		0x0C: "写需量清零时间",
		0x0D: "写事件清零",
		0x0E: "写负荷记录起始时间",
	}

	for code, name := range expected {
		cc, ok := LookupControlCode(code)
		if !ok {
			t.Errorf("LookupControlCode missing code 0x%02X", code)
			continue
		}
		if cc.Name != name {
			t.Errorf("LookupControlCode(0x%02X).Name = %q, want %q", code, cc.Name, name)
		}
	}
}

func TestControlCodesExtended(t *testing.T) {
	expectedCodes := []byte{0x07, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E}
	for _, code := range expectedCodes {
		_, ok := LookupControlCode(code)
		if !ok {
			t.Errorf("Control code 0x%02X not defined", code)
		}
	}
}

func TestFrameTypeExtended(t *testing.T) {
	if FrameTypeChangeBaudRate != 0x07 {
		t.Errorf("FrameTypeChangeBaudRate = 0x%02X, want 0x07", FrameTypeChangeBaudRate)
	}
	if FrameTypeWriteAddress != 0x0A {
		t.Errorf("FrameTypeWriteAddress = 0x%02X, want 0x0A", FrameTypeWriteAddress)
	}
	if FrameTypeWriteFreezePeriod != 0x0B {
		t.Errorf("FrameTypeWriteFreezePeriod = 0x%02X, want 0x0B", FrameTypeWriteFreezePeriod)
	}
	if FrameTypeWriteDemandClear != 0x0C {
		t.Errorf("FrameTypeWriteDemandClear = 0x%02X, want 0x0C", FrameTypeWriteDemandClear)
	}
	if FrameTypeWriteEventClear != 0x0D {
		t.Errorf("FrameTypeWriteEventClear = 0x%02X, want 0x0D", FrameTypeWriteEventClear)
	}
	if FrameTypeWriteProfileStart != 0x0E {
		t.Errorf("FrameTypeWriteProfileStart = 0x%02X, want 0x0E", FrameTypeWriteProfileStart)
	}
}
