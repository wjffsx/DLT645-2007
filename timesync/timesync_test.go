package timesync

import (
	"context"
	"encoding/hex"
	"testing"
	"time"

	dlt645 "github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/encoding"
	"github.com/wjffsx/DLT645-2007/transport"
)

func TestNewService(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	svc := NewService(client, 0)

	if svc == nil {
		t.Fatal("NewService returned nil")
	}
}

func TestNewService_DefaultThreshold(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	svc := NewService(client, 0)

	if svc.threshold != DefaultThreshold {
		t.Errorf("threshold = %v, want %v", svc.threshold, DefaultThreshold)
	}
}

func TestNewService_CustomThreshold(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	customThreshold := 10 * time.Second
	svc := NewService(client, customThreshold)

	if svc.threshold != customThreshold {
		t.Errorf("threshold = %v, want %v", svc.threshold, customThreshold)
	}
}

func TestNewService_NegativeThreshold(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	svc := NewService(client, -5*time.Second)

	if svc.threshold != DefaultThreshold {
		t.Errorf("negative threshold should default to %v, got %v", DefaultThreshold, svc.threshold)
	}
}

func TestDefaultThresholdValue(t *testing.T) {
	if DefaultThreshold != 30*time.Second {
		t.Errorf("DefaultThreshold = %v, want %v", DefaultThreshold, 30*time.Second)
	}
}

func TestReadMeterTime_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	svc := NewService(client, DefaultThreshold)

	diBytes, _ := hex.DecodeString("04000103")
	datetimeBCD := []byte{0x24, 0x06, 0x15, 0x06, 0x14, 0x30, 0x00}
	respData := append(diBytes, datetimeBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	meterTime, err := svc.ReadMeterTime(ctx, "000000000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meterTime.Year() != 2024 {
		t.Errorf("expected year 2024, got %d", meterTime.Year())
	}
	if meterTime.Month() != time.June {
		t.Errorf("expected month June, got %s", meterTime.Month())
	}
	if meterTime.Day() != 15 {
		t.Errorf("expected day 15, got %d", meterTime.Day())
	}
	if meterTime.Hour() != 14 {
		t.Errorf("expected hour 14, got %d", meterTime.Hour())
	}
	if meterTime.Minute() != 30 {
		t.Errorf("expected minute 30, got %d", meterTime.Minute())
	}
	if meterTime.Second() != 0 {
		t.Errorf("expected second 0, got %d", meterTime.Second())
	}
}

func TestCheckTimeOffset_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	svc := NewService(client, DefaultThreshold)

	now := time.Now()
	datetimeBCD := encoding.FormatDateTime(now)
	diBytes, _ := hex.DecodeString("04000103")
	respData := append(diBytes, datetimeBCD...)
	mock.SetResponse(dlt645.BuildFrame("000000000001", 0x81, respData))

	ctx := context.Background()
	result, err := svc.CheckTimeOffset(ctx, "000000000001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.MeterTime.IsZero() {
		t.Error("expected non-zero meter time")
	}
	if result.SystemTime.IsZero() {
		t.Error("expected non-zero system time")
	}
}
