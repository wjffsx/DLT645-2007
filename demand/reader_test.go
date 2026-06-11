package demand

import (
	"context"
	"encoding/hex"
	"testing"

	"github.com/wjffsx/DLT645-2007"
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

func TestPeriodTypeMapping(t *testing.T) {
	expected := map[string]struct {
		valueDI string
		timeDI  string
	}{
		"total":  {valueDI: "01010000", timeDI: "01010001"},
		"tip":    {valueDI: "01010100", timeDI: "01010101"},
		"peak":   {valueDI: "01010200", timeDI: "01010201"},
		"flat":   {valueDI: "01010300", timeDI: "01010301"},
		"valley": {valueDI: "01010400", timeDI: "01010401"},
	}

	for pt, want := range expected {
		got, ok := periodTypeToDI[pt]
		if !ok {
			t.Errorf("period type %q not found in mapping", pt)
			continue
		}
		if got.valueDI != want.valueDI {
			t.Errorf("period type %q valueDI = %q, want %q", pt, got.valueDI, want.valueDI)
		}
		if got.timeDI != want.timeDI {
			t.Errorf("period type %q timeDI = %q, want %q", pt, got.timeDI, want.timeDI)
		}
	}

	// Unknown period type should not exist
	_, ok := periodTypeToDI["unknown"]
	if ok {
		t.Error("unknown period type should not exist in mapping")
	}
}

func TestReadCurrentDemand_UnknownPeriodType(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001")

	_, err := reader.ReadCurrentDemand(nil, "unknown")
	if err == nil {
		t.Error("expected error for unknown period type")
	}
}

func TestReadCurrentDemand_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	reader := NewReader(client, "000000000001")

	diBytes, _ := hex.DecodeString("01010000")
	demandBCD := []byte{0x56, 0x34, 0x12}
	respData := append(diBytes, demandBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	data, err := reader.ReadCurrentDemand(ctx, "total")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.PeriodType != "total" {
		t.Errorf("expected period type 'total', got %q", data.PeriodType)
	}
	if data.DemandValue != 12.3456 {
		t.Errorf("expected demand value 12.3456, got %f", data.DemandValue)
	}
}

func TestReadAllCurrentDemand_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	reader := NewReader(client, "000000000001")

	diBytes, _ := hex.DecodeString("01010000")
	demandBCD := []byte{0x56, 0x34, 0x12}
	respData := append(diBytes, demandBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	results, err := reader.ReadAllCurrentDemand(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 5 {
		t.Errorf("expected 5 period types, got %d", len(results))
	}
}
