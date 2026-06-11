package freeze

import (
	"context"
	"fmt"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/encoding"
)

// Type defines freeze type.
type Type int

const (
	TypeDaily Type = iota + 1
	TypeMonthly
	TypeHourly
	TypeInstant
	TypeScheduled
)

// Data represents freeze data for a single period.
type Data struct {
	Date                  string
	ActiveEnergyForward   float64
	ActiveEnergyT1        float64
	ActiveEnergyT2        float64
	ActiveEnergyT3        float64
	ActiveEnergyT4        float64
	ActiveEnergyReverse   float64
	ReactiveEnergyForward float64
	ReactiveEnergyReverse float64
}

// Reader reads freeze data from a meter.
type Reader struct {
	client  *dlt645.Client
	address string
}

// NewReader creates a new freeze data reader.
func NewReader(client *dlt645.Client, address string) *Reader {
	return &Reader{client: client, address: address}
}

func (r *Reader) readFreezeData(ctx context.Context, prefix string, date string) (*Data, error) {
	result := &Data{Date: date}
	for _, field := range freezeDISuffixes {
		di := prefix + field.suffix
		data, err := r.client.ReadData(ctx, r.address, di)
		if err != nil {
			continue
		}
		if len(data) >= 4 {
			*field.target(result) = encoding.ParseValue(data[:4], 2)
		}
	}
	return result, nil
}

// ReadDailyFreeze reads daily freeze data for a specific date.
func (r *Reader) ReadDailyFreeze(ctx context.Context, date string) (*Data, error) {
	return r.readFreezeData(ctx, "001", date)
}

// ReadMonthlyFreeze reads monthly freeze data.
func (r *Reader) ReadMonthlyFreeze(ctx context.Context, date string) (*Data, error) {
	return r.readFreezeData(ctx, "005", date)
}

// ReadDailyFreezeRange reads daily freeze data for a date range.
func (r *Reader) ReadDailyFreezeRange(ctx context.Context, start, end time.Time) ([]*Data, error) {
	var results []*Data

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		data, err := r.ReadDailyFreeze(ctx, dateStr)
		if err != nil {
			continue
		}
		results = append(results, data)
	}

	return results, nil
}

// ReadMonthlyFreezeRange reads monthly freeze data for a range.
func (r *Reader) ReadMonthlyFreezeRange(ctx context.Context, start, end time.Time) ([]*Data, error) {
	var results []*Data

	year, month := start.Year(), start.Month()
	endYear, endMonth := end.Year(), end.Month()

	for {
		if year > endYear || (year == endYear && month > endMonth) {
			break
		}

		dateStr := fmt.Sprintf("%04d-%02d", year, month)
		data, err := r.ReadMonthlyFreeze(ctx, dateStr)
		if err != nil {
			continue
		}
		results = append(results, data)

		month++
		if month > 12 {
			month = 1
			year++
		}
	}

	return results, nil
}

// SendFreezeCommand sends a freeze command to the meter.
func (r *Reader) SendFreezeCommand(ctx context.Context, freezeType Type, freezeTime time.Time) error {
	var typeCode byte
	switch freezeType {
	case TypeDaily:
		typeCode = 0x01
	case TypeMonthly:
		typeCode = 0x02
	case TypeHourly:
		typeCode = 0x03
	case TypeInstant:
		typeCode = 0x04
	case TypeScheduled:
		typeCode = 0x05
	default:
		return fmt.Errorf("unknown freeze type: %d", freezeType)
	}

	freezeTimeBCD := encoding.FormatDateTime(freezeTime)
	return r.client.Freeze(ctx, r.address, typeCode, freezeTimeBCD)
}
