package freeze

import (
	"context"
	"encoding/hex"
	"testing"

	dlt645 "github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func TestNewReader(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001")
	if reader == nil {
		t.Fatal("reader is nil")
	}
	if reader.address != "000000000001" {
		t.Errorf("address = %q, want %q", reader.address, "000000000001")
	}
}

func TestParseFreezeData(t *testing.T) {
	forwardEnergy := []byte{0x56, 0x34, 0x12, 0x00}
	reverseEnergy := []byte{0x78, 0x56, 0x34, 0x00}
	t1Energy := []byte{0x10, 0x00, 0x00, 0x00}

	data := map[string][]byte{
		"00100000": forwardEnergy,
		"00110000": reverseEnergy,
		"00100100": t1Energy,
	}

	result := ParseFreezeDataWithDate(data, "2024-01-15")

	if result.Date != "2024-01-15" {
		t.Errorf("date = %q, want %q", result.Date, "2024-01-15")
	}
	if result.ActiveEnergyForward != 1234.56 {
		t.Errorf("forward energy = %f, want 1234.56", result.ActiveEnergyForward)
	}
	if result.ActiveEnergyReverse != 3456.78 {
		t.Errorf("reverse energy = %f, want 3456.78", result.ActiveEnergyReverse)
	}
	if result.ActiveEnergyT1 != 0.10 {
		t.Errorf("T1 energy = %f, want 0.10", result.ActiveEnergyT1)
	}
}

func TestParseFreezeData_Monthly(t *testing.T) {
	forwardEnergy := []byte{0x56, 0x34, 0x12, 0x00}

	data := map[string][]byte{
		"00500000": forwardEnergy,
	}

	result := ParseFreezeDataWithDate(data, "2024-01")

	if result.ActiveEnergyForward != 1234.56 {
		t.Errorf("forward energy = %f, want 1234.56", result.ActiveEnergyForward)
	}
}

func TestParseFreezeData_Empty(t *testing.T) {
	data := map[string][]byte{}
	result := ParseFreezeDataWithDate(data, "")

	if result.Date != "" {
		t.Errorf("date = %q, want empty", result.Date)
	}
	if result.ActiveEnergyForward != 0 {
		t.Errorf("forward energy = %f, want 0", result.ActiveEnergyForward)
	}
}

func TestFreezeTypeConstants(t *testing.T) {
	if TypeDaily != 1 {
		t.Errorf("TypeDaily = %d, want 1", TypeDaily)
	}
	if TypeMonthly != 2 {
		t.Errorf("TypeMonthly = %d, want 2", TypeMonthly)
	}
	if TypeHourly != 3 {
		t.Errorf("TypeHourly = %d, want 3", TypeHourly)
	}
	if TypeInstant != 4 {
		t.Errorf("TypeInstant = %d, want 4", TypeInstant)
	}
	if TypeScheduled != 5 {
		t.Errorf("TypeScheduled = %d, want 5", TypeScheduled)
	}
}

func TestReadDailyFreeze_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	reader := NewReader(client, "000000000001")

	energyBCD := []byte{0x56, 0x34, 0x12, 0x00}
	diBytes, _ := hex.DecodeString("00100000")
	respData := append(diBytes, energyBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	data, err := reader.ReadDailyFreeze(ctx, "2024-01-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Date != "2024-01-15" {
		t.Errorf("expected date '2024-01-15', got %q", data.Date)
	}
}
