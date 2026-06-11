package encoding

import "testing"

func TestParseMeterStatus(t *testing.T) {
	// Bit 0 (DirectionReversed) and Bit 3 (BatteryLow) set
	data := []byte{0x09, 0x00} // 0b00001001
	got, err := ParseMeterStatus(data)
	if err != nil {
		t.Fatalf("ParseMeterStatus returned error: %v", err)
	}

	if !got.DirectionReversed {
		t.Error("DirectionReversed should be true")
	}
	if got.ReactiveDirection {
		t.Error("ReactiveDirection should be false")
	}
	if got.TimeSwitched {
		t.Error("TimeSwitched should be false")
	}
	if !got.BatteryLow {
		t.Error("BatteryLow should be true")
	}
	if got.ProgrammingEnabled {
		t.Error("ProgrammingEnabled should be false")
	}
	if got.DemandCleared {
		t.Error("DemandCleared should be false")
	}
	if got.DemandOverflow {
		t.Error("DemandOverflow should be false")
	}
}

func TestParseMeterStatusAllSet(t *testing.T) {
	// All bits 0-6 set: 0b01111111 = 0x7F
	data := []byte{0x7F, 0x00}
	got, err := ParseMeterStatus(data)
	if err != nil {
		t.Fatalf("ParseMeterStatus returned error: %v", err)
	}

	if !got.DirectionReversed || !got.ReactiveDirection || !got.TimeSwitched ||
		!got.BatteryLow || !got.ProgrammingEnabled || !got.DemandCleared || !got.DemandOverflow {
		t.Error("all status bits should be true")
	}
}

func TestParseMeterStatusNoneSet(t *testing.T) {
	data := []byte{0x00, 0x00}
	got, err := ParseMeterStatus(data)
	if err != nil {
		t.Fatalf("ParseMeterStatus returned error: %v", err)
	}

	if got.DirectionReversed || got.ReactiveDirection || got.TimeSwitched ||
		got.BatteryLow || got.ProgrammingEnabled || got.DemandCleared || got.DemandOverflow {
		t.Error("no status bits should be true")
	}
}

func TestParseMeterStatusShortData(t *testing.T) {
	_, err := ParseMeterStatus([]byte{0x01})
	if err == nil {
		t.Error("expected error for short data")
	}
}

func TestParseGridStatus(t *testing.T) {
	// Bit 0 (OverVoltageA) and Bit 8 (OverCurrentC) set
	// 0b0000000100000001 = 0x0101
	data := []byte{0x01, 0x01}
	got, err := ParseGridStatus(data)
	if err != nil {
		t.Fatalf("ParseGridStatus returned error: %v", err)
	}

	if !got.OverVoltageA {
		t.Error("OverVoltageA should be true")
	}
	if got.OverVoltageB {
		t.Error("OverVoltageB should be false")
	}
	if got.OverVoltageC {
		t.Error("OverVoltageC should be false")
	}
	if got.UnderVoltageA {
		t.Error("UnderVoltageA should be false")
	}
	if !got.OverCurrentC {
		t.Error("OverCurrentC should be true")
	}
	if got.PowerReversed {
		t.Error("PowerReversed should be false")
	}
}

func TestParseGridStatusAllSet(t *testing.T) {
	// Bits 0-9 all set: 0b0000001111111111 = 0x03FF
	data := []byte{0xFF, 0x03}
	got, err := ParseGridStatus(data)
	if err != nil {
		t.Fatalf("ParseGridStatus returned error: %v", err)
	}

	if !got.OverVoltageA || !got.OverVoltageB || !got.OverVoltageC ||
		!got.UnderVoltageA || !got.UnderVoltageB || !got.UnderVoltageC ||
		!got.OverCurrentA || !got.OverCurrentB || !got.OverCurrentC || !got.PowerReversed {
		t.Error("all grid status bits should be true")
	}
}

func TestParseGridStatusShortData(t *testing.T) {
	_, err := ParseGridStatus([]byte{0x01})
	if err == nil {
		t.Error("expected error for short data")
	}
}
