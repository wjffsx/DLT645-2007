package encoding

import "fmt"

// MeterStatus represents meter running status word
type MeterStatus struct {
	DirectionReversed  bool // Bit 0: 正反向
	ReactiveDirection  bool // Bit 1: 无功方向
	TimeSwitched       bool // Bit 2: 时段切换
	BatteryLow         bool // Bit 3: 电池欠压
	ProgrammingEnabled bool // Bit 4: 编程允许
	DemandCleared      bool // Bit 5: 需量清零
	DemandOverflow     bool // Bit 6: 需量超限
	Reserved           byte // Bit 7: reserved
}

// ParseMeterStatus parses 2-byte meter status word
func ParseMeterStatus(data []byte) (*MeterStatus, error) {
	if len(data) < 2 {
		return nil, fmt.Errorf("need 2 bytes for meter status, got %d", len(data))
	}

	word := uint16(data[0]) | uint16(data[1])<<8

	return &MeterStatus{
		DirectionReversed:  word&(1<<0) != 0,
		ReactiveDirection:  word&(1<<1) != 0,
		TimeSwitched:       word&(1<<2) != 0,
		BatteryLow:         word&(1<<3) != 0,
		ProgrammingEnabled: word&(1<<4) != 0,
		DemandCleared:      word&(1<<5) != 0,
		DemandOverflow:     word&(1<<6) != 0,
		Reserved:           byte((word >> 7) & 0x01),
	}, nil
}

// GridStatus represents grid running status word
type GridStatus struct {
	OverVoltageA  bool // A相过压
	OverVoltageB  bool // B相过压
	OverVoltageC  bool // C相过压
	UnderVoltageA bool // A相欠压
	UnderVoltageB bool // B相欠压
	UnderVoltageC bool // C相欠压
	OverCurrentA  bool // A相过流
	OverCurrentB  bool // B相过流
	OverCurrentC  bool // C相过流
	PowerReversed bool // 功率反向
	Reserved      byte
}

// ParseGridStatus parses 2-byte grid status word
func ParseGridStatus(data []byte) (*GridStatus, error) {
	if len(data) < 2 {
		return nil, fmt.Errorf("need 2 bytes for grid status, got %d", len(data))
	}

	word := uint16(data[0]) | uint16(data[1])<<8

	return &GridStatus{
		OverVoltageA:  word&(1<<0) != 0,
		OverVoltageB:  word&(1<<1) != 0,
		OverVoltageC:  word&(1<<2) != 0,
		UnderVoltageA: word&(1<<3) != 0,
		UnderVoltageB: word&(1<<4) != 0,
		UnderVoltageC: word&(1<<5) != 0,
		OverCurrentA:  word&(1<<6) != 0,
		OverCurrentB:  word&(1<<7) != 0,
		OverCurrentC:  word&(1<<8) != 0,
		PowerReversed: word&(1<<9) != 0,
		Reserved:      byte((word >> 10) & 0x3F),
	}, nil
}
