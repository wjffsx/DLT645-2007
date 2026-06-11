package encoding

import (
	"fmt"
	"time"
)

// ParseDateTime parses 7-byte BCD datetime: YYMMDDWWhhmmss.
// Returns time.Time in local timezone.
func ParseDateTime(data []byte) (time.Time, error) {
	if len(data) < 7 {
		return time.Time{}, fmt.Errorf("need 7 bytes for datetime, got %d", len(data))
	}

	year := int(DecodeBCD(data[0:1])) + 2000
	month := int(DecodeBCD(data[1:2]))
	day := int(DecodeBCD(data[2:3]))
	hour := int(DecodeBCD(data[4:5]))
	minute := int(DecodeBCD(data[5:6]))
	second := int(DecodeBCD(data[6:7]))

	if month < 1 || month > 12 {
		return time.Time{}, fmt.Errorf("invalid month: %d", month)
	}
	if day < 1 || day > 31 {
		return time.Time{}, fmt.Errorf("invalid day: %d", day)
	}
	if hour > 23 {
		return time.Time{}, fmt.Errorf("invalid hour: %d", hour)
	}
	if minute > 59 {
		return time.Time{}, fmt.Errorf("invalid minute: %d", minute)
	}
	if second > 59 {
		return time.Time{}, fmt.Errorf("invalid second: %d", second)
	}

	return time.Date(year, time.Month(month), day, hour, minute, second, 0, time.Local), nil
}

// FormatDateTime encodes time.Time to 7-byte BCD: YYMMDDWWhhmmss.
func FormatDateTime(t time.Time) []byte {
	result := make([]byte, 7)
	result[0] = EncodeBCD(t.Year()-2000, 1)[0]
	result[1] = EncodeBCD(int(t.Month()), 1)[0]
	result[2] = EncodeBCD(t.Day(), 1)[0]

	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	result[3] = EncodeBCD(weekday, 1)[0]

	result[4] = EncodeBCD(t.Hour(), 1)[0]
	result[5] = EncodeBCD(t.Minute(), 1)[0]
	result[6] = EncodeBCD(t.Second(), 1)[0]

	return result
}

// FormatBroadcastTime encodes time.Time to 6-byte BCD for broadcast time sync: ssmmHHddMMYY.
func FormatBroadcastTime(t time.Time) []byte {
	return []byte{
		EncodeBCD(t.Second(), 1)[0],
		EncodeBCD(t.Minute(), 1)[0],
		EncodeBCD(t.Hour(), 1)[0],
		EncodeBCD(t.Day(), 1)[0],
		EncodeBCD(int(t.Month()), 1)[0],
		EncodeBCD(t.Year()%100, 1)[0],
	}
}

// ParseLoadProfileTimestamp parses 5-byte load profile timestamp: MMDDhhmm.
func ParseLoadProfileTimestamp(data []byte) (time.Time, error) {
	if len(data) < 4 {
		return time.Time{}, fmt.Errorf("need at least 4 bytes for load profile timestamp, got %d", len(data))
	}

	month := int(DecodeBCD(data[0:1]))
	day := int(DecodeBCD(data[1:2]))
	hour := int(DecodeBCD(data[2:3]))
	minute := int(DecodeBCD(data[3:4]))

	if month < 1 || month > 12 {
		return time.Time{}, fmt.Errorf("invalid month: %d", month)
	}
	if day < 1 || day > 31 {
		return time.Time{}, fmt.Errorf("invalid day: %d", day)
	}
	if hour > 23 {
		return time.Time{}, fmt.Errorf("invalid hour: %d", hour)
	}
	if minute > 59 {
		return time.Time{}, fmt.Errorf("invalid minute: %d", minute)
	}

	year := time.Now().Year()
	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.Local), nil
}
