package profile

import (
	"context"
	"fmt"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/encoding"
)

// Record represents a single load profile record.
type Record struct {
	Timestamp time.Time
	Values    map[string]float64
	Quality   int
}

// Config holds load profile configuration read from meter.
type Config struct {
	StartTime   time.Time
	IntervalMin int
	SchemeID    int
	RecordCount int
}

// Reader reads load profile data from a meter.
type Reader struct {
	client  *dlt645.Client
	address string
	scheme  *Scheme
}

// NewReader creates a new load profile reader.
func NewReader(client *dlt645.Client, address string, scheme *Scheme) *Reader {
	return &Reader{
		client:  client,
		address: address,
		scheme:  scheme,
	}
}

// ReadConfig reads load profile configuration from meter.
func (r *Reader) ReadConfig(ctx context.Context) (*Config, error) {
	startTimeData, err := r.client.ReadData(ctx, r.address, "03000000")
	if err != nil {
		return nil, fmt.Errorf("read start time: %w", err)
	}

	startTime, err := encoding.ParseLoadProfileTimestamp(startTimeData)
	if err != nil {
		return nil, fmt.Errorf("parse start time: %w", err)
	}

	intervalData, err := r.client.ReadData(ctx, r.address, "03000001")
	if err != nil {
		return nil, fmt.Errorf("read interval: %w", err)
	}

	intervalMin := int(encoding.DecodeBCD(intervalData))

	return &Config{
		StartTime:   startTime,
		IntervalMin: intervalMin,
	}, nil
}

// ReadAll reads all load profile records.
func (r *Reader) ReadAll(ctx context.Context) ([]Record, error) {
	var allData []byte
	seq := 0

	for {
		data, hasMore, err := r.client.ReadBlock(ctx, r.address, "03000002", seq)
		if err != nil {
			return nil, fmt.Errorf("read block seq %d: %w", seq, err)
		}
		allData = append(allData, data...)
		seq++

		if !hasMore {
			break
		}
	}

	return r.ParseBlock(allData)
}

// ReadRange reads load profile records within a time range.
func (r *Reader) ReadRange(ctx context.Context, start, end time.Time) ([]Record, error) {
	records, err := r.ReadAll(ctx)
	if err != nil {
		return nil, err
	}

	var filtered []Record
	for _, rec := range records {
		if (rec.Timestamp.Equal(start) || rec.Timestamp.After(start)) &&
			(rec.Timestamp.Equal(end) || rec.Timestamp.Before(end)) {
			filtered = append(filtered, rec)
		}
	}

	return filtered, nil
}

// ParseBlock parses a raw data block into records.
func (r *Reader) ParseBlock(data []byte) ([]Record, error) {
	recordSize := r.scheme.RecordBytes
	if recordSize <= 0 {
		return nil, fmt.Errorf("invalid record size: %d", recordSize)
	}

	if len(data) < recordSize {
		return nil, fmt.Errorf("data too short: got %d bytes, need at least %d", len(data), recordSize)
	}

	var records []Record
	offset := 0

	for offset+recordSize <= len(data) {
		rec, err := r.parseRecord(data[offset : offset+recordSize])
		if err != nil {
			return records, fmt.Errorf("parse record at offset %d: %w", offset, err)
		}
		records = append(records, rec)
		offset += recordSize
	}

	return records, nil
}

// parseRecord parses a single record from raw bytes.
// Record format: MMDDhhmm (4 bytes) + interval (1 byte) + quality (1 byte) + data items
func (r *Reader) parseRecord(data []byte) (Record, error) {
	if len(data) < 6 {
		return Record{}, fmt.Errorf("record data too short: %d", len(data))
	}

	ts, err := encoding.ParseLoadProfileTimestamp(data[0:4])
	if err != nil {
		return Record{}, fmt.Errorf("parse timestamp: %w", err)
	}

	quality := int(data[5])

	values := make(map[string]float64)
	offset := 6

	for _, item := range r.scheme.DataItems {
		if offset+item.Bytes > len(data) {
			return Record{}, fmt.Errorf("insufficient data for item %s: need %d bytes at offset %d", item.DI, item.Bytes, offset)
		}
		values[item.DI] = encoding.ParseValue(data[offset:offset+item.Bytes], item.Decimals)
		offset += item.Bytes
	}

	return Record{
		Timestamp: ts,
		Values:    values,
		Quality:   quality,
	}, nil
}
