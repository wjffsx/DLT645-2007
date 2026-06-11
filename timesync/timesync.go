package timesync

import (
	"context"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/encoding"
)

// DefaultThreshold is the default time synchronization threshold (30 seconds)
const DefaultThreshold = 30 * time.Second

// meterTimeDI is the data identifier for current date and time (7 bytes)
const meterTimeDI = "04000103"

// Result represents time synchronization result
type Result struct {
	MeterTime  time.Time
	SystemTime time.Time
	Offset     time.Duration
	Synced     bool
}

// Service provides time synchronization functionality
type Service struct {
	client    *dlt645.Client
	threshold time.Duration
}

// NewService creates a new time sync service
func NewService(client *dlt645.Client, threshold time.Duration) *Service {
	if threshold <= 0 {
		threshold = DefaultThreshold
	}
	return &Service{
		client:    client,
		threshold: threshold,
	}
}

// ReadMeterTime reads the meter's current date and time
func (s *Service) ReadMeterTime(ctx context.Context, address string) (time.Time, error) {
	data, err := s.client.ReadData(ctx, address, meterTimeDI)
	if err != nil {
		return time.Time{}, err
	}

	if len(data) < 7 {
		return time.Time{}, err
	}

	return encoding.ParseDateTime(data[:7])
}

// CheckTimeOffset checks the time offset between meter and system
func (s *Service) CheckTimeOffset(ctx context.Context, address string) (*Result, error) {
	meterTime, err := s.ReadMeterTime(ctx, address)
	if err != nil {
		return nil, err
	}

	systemTime := time.Now()
	offset := systemTime.Sub(meterTime)
	if offset < 0 {
		offset = -offset
	}

	return &Result{
		MeterTime:  meterTime,
		SystemTime: systemTime,
		Offset:     offset,
		Synced:     offset <= s.threshold,
	}, nil
}

// SyncTime synchronizes the meter time if offset exceeds threshold
func (s *Service) SyncTime(ctx context.Context, address string) (*Result, error) {
	result, err := s.CheckTimeOffset(ctx, address)
	if err != nil {
		return nil, err
	}

	if result.Offset > s.threshold {
		if err := s.client.BroadcastTimeSync(ctx, time.Now()); err != nil {
			return nil, err
		}
		result.Synced = true
	}

	return result, nil
}

// BroadcastSyncTime broadcasts time synchronization to all meters
func (s *Service) BroadcastSyncTime(ctx context.Context) error {
	return s.client.BroadcastTimeSync(ctx, time.Now())
}
