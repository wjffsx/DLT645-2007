package encoding

import (
	"testing"
	"time"
)

func TestParseDateTime(t *testing.T) {
	// 2024-06-15 (Saturday=6) 14:30:00
	// BCD: YY=0x24, MM=0x06, DD=0x15, WW=0x06, hh=0x14, mm=0x30, ss=0x00
	data := []byte{0x24, 0x06, 0x15, 0x06, 0x14, 0x30, 0x00}

	got, err := ParseDateTime(data)
	if err != nil {
		t.Fatalf("ParseDateTime returned error: %v", err)
	}

	if got.Year() != 2024 {
		t.Errorf("Year = %d, want 2024", got.Year())
	}
	if got.Month() != time.June {
		t.Errorf("Month = %d, want June", got.Month())
	}
	if got.Day() != 15 {
		t.Errorf("Day = %d, want 15", got.Day())
	}
	if got.Hour() != 14 {
		t.Errorf("Hour = %d, want 14", got.Hour())
	}
	if got.Minute() != 30 {
		t.Errorf("Minute = %d, want 30", got.Minute())
	}
	if got.Second() != 0 {
		t.Errorf("Second = %d, want 0", got.Second())
	}
}

func TestParseDateTimeErrors(t *testing.T) {
	_, err := ParseDateTime([]byte{0x24, 0x06})
	if err == nil {
		t.Error("expected error for short data")
	}

	_, err = ParseDateTime([]byte{0x24, 0x13, 0x15, 0x06, 0x14, 0x30, 0x00})
	if err == nil {
		t.Error("expected error for invalid month")
	}
}

func TestFormatDateTime(t *testing.T) {
	// Monday 2024-01-15 10:20:30
	tm := time.Date(2024, 1, 15, 10, 20, 30, 0, time.Local)
	got := FormatDateTime(tm)

	if len(got) != 7 {
		t.Fatalf("FormatDateTime length = %d, want 7", len(got))
	}

	// Round-trip
	parsed, err := ParseDateTime(got)
	if err != nil {
		t.Fatalf("ParseDateTime(round-trip) returned error: %v", err)
	}

	if parsed.Year() != 2024 || parsed.Month() != time.January || parsed.Day() != 15 {
		t.Errorf("round-trip date = %v, want 2024-01-15", parsed)
	}
	if parsed.Hour() != 10 || parsed.Minute() != 20 || parsed.Second() != 30 {
		t.Errorf("round-trip time = %v, want 10:20:30", parsed)
	}
}

func TestParseLoadProfileTimestamp(t *testing.T) {
	// MM=0x06, DD=0x15, hh=0x14, mm=0x30
	data := []byte{0x06, 0x15, 0x14, 0x30}
	got, err := ParseLoadProfileTimestamp(data)
	if err != nil {
		t.Fatalf("ParseLoadProfileTimestamp returned error: %v", err)
	}
	if got.Month() != time.June || got.Day() != 15 || got.Hour() != 14 || got.Minute() != 30 {
		t.Errorf("ParseLoadProfileTimestamp = %v, want June 15 14:30", got)
	}
}

func TestWeekdayEncoding(t *testing.T) {
	// Sunday should encode as 7
	sunday := time.Date(2024, 1, 7, 0, 0, 0, 0, time.Local) // Jan 7, 2024 is Sunday
	got := FormatDateTime(sunday)
	weekdayBCD := got[3]
	if weekdayBCD != 0x07 {
		t.Errorf("Sunday weekday BCD = 0x%02X, want 0x07", weekdayBCD)
	}

	// Monday should encode as 1
	monday := time.Date(2024, 1, 8, 0, 0, 0, 0, time.Local)
	got = FormatDateTime(monday)
	weekdayBCD = got[3]
	if weekdayBCD != 0x01 {
		t.Errorf("Monday weekday BCD = 0x%02X, want 0x01", weekdayBCD)
	}
}
