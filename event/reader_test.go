package event

import (
	"context"
	"encoding/hex"
	"testing"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func TestEventTypeMapping(t *testing.T) {
	expectedTypes := []Type{
		TypeOverCurrent,
		TypeVoltageLoss,
		TypeFullVoltageLoss,
		TypePhaseLoss,
		TypeCurrentLoss,
		TypeVoltageReverse,
		TypeCurrentReverse,
		TypeOverVoltage,
		TypeUnderVoltage,
	}

	for _, eventType := range expectedTypes {
		dis, ok := eventDI[eventType]
		if !ok {
			t.Errorf("event type %q not found in eventDI map", eventType)
			continue
		}

		// Count and total time DI should always be present
		if dis[0] == "" {
			t.Errorf("event type %q missing count DI", eventType)
		}
		if dis[1] == "" {
			t.Errorf("event type %q missing total time DI", eventType)
		}
	}
}

func TestEventDIOverCurrent(t *testing.T) {
	dis := eventDI[TypeOverCurrent]
	if dis[0] != "03010000" {
		t.Errorf("over_current count DI = %q, want %q", dis[0], "03010000")
	}
	if dis[1] != "03010001" {
		t.Errorf("over_current total time DI = %q, want %q", dis[1], "03010001")
	}
	if dis[2] != "03010002" {
		t.Errorf("over_current last start DI = %q, want %q", dis[2], "03010002")
	}
	if dis[3] != "03010003" {
		t.Errorf("over_current last end DI = %q, want %q", dis[3], "03010003")
	}
}

func TestEventDIVoltageLoss(t *testing.T) {
	dis := eventDI[TypeVoltageLoss]
	if dis[0] != "03020000" {
		t.Errorf("voltage_loss count DI = %q, want %q", dis[0], "03020000")
	}
	if dis[1] != "03020001" {
		t.Errorf("voltage_loss total time DI = %q, want %q", dis[1], "03020001")
	}
}

func TestEventDIFullVoltageLoss(t *testing.T) {
	dis := eventDI[TypeFullVoltageLoss]
	if dis[0] != "03030000" {
		t.Errorf("full_voltage_loss count DI = %q, want %q", dis[0], "03030000")
	}
	if dis[1] != "03030001" {
		t.Errorf("full_voltage_loss total time DI = %q, want %q", dis[1], "03030001")
	}
	// Full voltage loss has no start/end time DI
	if dis[2] != "" {
		t.Errorf("full_voltage_loss last start DI should be empty, got %q", dis[2])
	}
	if dis[3] != "" {
		t.Errorf("full_voltage_loss last end DI should be empty, got %q", dis[3])
	}
}

func TestNewReader(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001")

	if reader == nil {
		t.Fatal("NewReader returned nil")
	}
	if reader.address != "000000000001" {
		t.Errorf("reader.address = %q, want %q", reader.address, "000000000001")
	}
}

func TestAllEventTypesHaveDI(t *testing.T) {
	allTypes := []Type{
		TypeOverCurrent,
		TypeVoltageLoss,
		TypeFullVoltageLoss,
		TypePhaseLoss,
		TypeCurrentLoss,
		TypeVoltageReverse,
		TypeCurrentReverse,
		TypeOverVoltage,
		TypeUnderVoltage,
	}

	if len(allTypes) != len(eventDI) {
		t.Errorf("number of event types (%d) does not match eventDI map entries (%d)", len(allTypes), len(eventDI))
	}
}

func TestReadEventSummary_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	reader := NewReader(client, "000000000001")

	diBytes, _ := hex.DecodeString("03010000")
	countBCD := []byte{0x05, 0x00, 0x00}
	respData := append(diBytes, countBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	summary, err := reader.ReadEventSummary(ctx, TypeOverCurrent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Type != TypeOverCurrent {
		t.Errorf("expected type TypeOverCurrent, got %s", summary.Type)
	}
	if summary.Count != 5 {
		t.Errorf("expected count 5, got %d", summary.Count)
	}
}

func TestReadAllEventSummary_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	reader := NewReader(client, "000000000001")

	diBytes, _ := hex.DecodeString("03010000")
	countBCD := []byte{0x00, 0x00, 0x00}
	respData := append(diBytes, countBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	results, err := reader.ReadAllEventSummary(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 9 {
		t.Errorf("expected 9 event types, got %d", len(results))
	}
}
