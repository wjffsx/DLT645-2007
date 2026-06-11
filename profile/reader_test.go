package profile

import (
	"testing"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func TestGetScheme(t *testing.T) {
	s1, ok := GetScheme(1)
	if !ok {
		t.Fatal("scheme 1 not found")
	}
	if s1.Name != "有功电能" {
		t.Errorf("scheme 1 name = %q, want %q", s1.Name, "有功电能")
	}
	if len(s1.DataItems) != 1 {
		t.Errorf("scheme 1 data items = %d, want 1", len(s1.DataItems))
	}
	if s1.RecordBytes != 10 {
		t.Errorf("scheme 1 record bytes = %d, want 10", s1.RecordBytes)
	}

	s2, ok := GetScheme(2)
	if !ok {
		t.Fatal("scheme 2 not found")
	}
	if len(s2.DataItems) != 2 {
		t.Errorf("scheme 2 data items = %d, want 2", len(s2.DataItems))
	}
	if s2.RecordBytes != 14 {
		t.Errorf("scheme 2 record bytes = %d, want 14", s2.RecordBytes)
	}

	s3, ok := GetScheme(3)
	if !ok {
		t.Fatal("scheme 3 not found")
	}
	if len(s3.DataItems) != 3 {
		t.Errorf("scheme 3 data items = %d, want 3", len(s3.DataItems))
	}
	if s3.RecordBytes != 17 {
		t.Errorf("scheme 3 record bytes = %d, want 17", s3.RecordBytes)
	}

	_, ok = GetScheme(99)
	if ok {
		t.Error("scheme 99 should not exist")
	}
}

func TestNewReader(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001", &Scheme1)
	if reader == nil {
		t.Fatal("reader is nil")
	}
	if reader.address != "000000000001" {
		t.Errorf("address = %q, want %q", reader.address, "000000000001")
	}
}

func TestParseBlock_Scheme1(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001", &Scheme1)

	// Build a test record: MMDDhhmm + interval + quality + 4-byte BCD energy
	// Date: 03月15日 08:00 -> BCD: 0x03, 0x15, 0x08, 0x00
	// Interval: 15 min -> BCD: 0x15
	// Quality: 0x00
	// Energy: 1234.56 kWh -> BCD 4 bytes: 0x56, 0x34, 0x12, 0x00 (little-endian, 2 decimals)
	data := []byte{
		0x03, 0x15, 0x08, 0x00, // MMDDhhmm
		0x15,                   // interval
		0x00,                   // quality
		0x56, 0x34, 0x12, 0x00, // energy BCD
	}

	records, err := reader.ParseBlock(data)
	if err != nil {
		t.Fatalf("ParseBlock error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("records count = %d, want 1", len(records))
	}

	rec := records[0]
	if rec.Timestamp.Month() != time.March {
		t.Errorf("month = %d, want %d", rec.Timestamp.Month(), time.March)
	}
	if rec.Timestamp.Day() != 15 {
		t.Errorf("day = %d, want 15", rec.Timestamp.Day())
	}
	if rec.Timestamp.Hour() != 8 {
		t.Errorf("hour = %d, want 8", rec.Timestamp.Hour())
	}
	if rec.Timestamp.Minute() != 0 {
		t.Errorf("minute = %d, want 0", rec.Timestamp.Minute())
	}

	val, ok := rec.Values["00010000"]
	if !ok {
		t.Fatal("energy value not found")
	}
	// BCD 0x56,0x34,0x12,0x00 = 123456, with 2 decimals = 1234.56
	if val != 1234.56 {
		t.Errorf("energy = %f, want 1234.56", val)
	}
}

func TestParseBlock_Scheme2(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001", &Scheme2)

	data := []byte{
		0x03, 0x15, 0x08, 0x00, // MMDDhhmm
		0x15,                   // interval
		0x00,                   // quality
		0x56, 0x34, 0x12, 0x00, // active energy BCD
		0x78, 0x56, 0x34, 0x00, // reactive energy BCD
	}

	records, err := reader.ParseBlock(data)
	if err != nil {
		t.Fatalf("ParseBlock error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("records count = %d, want 1", len(records))
	}

	rec := records[0]
	if len(rec.Values) != 2 {
		t.Errorf("values count = %d, want 2", len(rec.Values))
	}
}

func TestParseBlock_MultipleRecords(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001", &Scheme1)

	// Two records
	data := []byte{
		0x03, 0x15, 0x08, 0x00, // record 1: MMDDhhmm
		0x15, 0x00, // interval, quality
		0x56, 0x34, 0x12, 0x00, // energy
		0x03, 0x15, 0x08, 0x15, // record 2: MMDDhhmm (08:15)
		0x15, 0x00, // interval, quality
		0x66, 0x34, 0x12, 0x00, // energy
	}

	records, err := reader.ParseBlock(data)
	if err != nil {
		t.Fatalf("ParseBlock error: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("records count = %d, want 2", len(records))
	}
}

func TestParseBlock_DataTooShort(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	reader := NewReader(client, "000000000001", &Scheme1)

	data := []byte{0x01, 0x02, 0x03} // too short

	_, err := reader.ParseBlock(data)
	if err == nil {
		t.Error("expected error for short data")
	}
}
