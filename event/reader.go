package event

import (
	"context"
	"fmt"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/encoding"
)

// Type represents event type
type Type string

const (
	TypeOverCurrent     Type = "over_current"
	TypeVoltageLoss     Type = "voltage_loss"
	TypeFullVoltageLoss Type = "full_voltage_loss"
	TypePhaseLoss       Type = "phase_loss"
	TypeCurrentLoss     Type = "current_loss"
	TypeVoltageReverse  Type = "voltage_reverse"
	TypeCurrentReverse  Type = "current_reverse"
	TypeOverVoltage     Type = "over_voltage"
	TypeUnderVoltage    Type = "under_voltage"
)

// eventDI maps event types to their DI codes: [count, totalTime, lastStart, lastEnd]
var eventDI = map[Type][4]string{
	TypeOverCurrent:     {"03010000", "03010001", "03010002", "03010003"},
	TypeVoltageLoss:     {"03020000", "03020001", "03020002", "03020003"},
	TypeFullVoltageLoss: {"03030000", "03030001", "", ""},
	TypePhaseLoss:       {"03040000", "03040001", "03040002", "03040003"},
	TypeCurrentLoss:     {"03050000", "03050001", "03050002", "03050003"},
	TypeVoltageReverse:  {"03060000", "03060001", "03060002", "03060003"},
	TypeCurrentReverse:  {"03070000", "03070001", "03070002", "03070003"},
	TypeOverVoltage:     {"03080000", "03080001", "03080002", "03080003"},
	TypeUnderVoltage:    {"03090000", "03090001", "03090002", "03090003"},
}

// Summary represents event summary data
type Summary struct {
	Type      Type
	Count     int
	TotalTime time.Duration
	LastStart time.Time
	LastEnd   time.Time
}

// Reader provides event data reading functionality.
type Reader struct {
	client  *dlt645.Client
	address string
}

// NewReader creates a new event data reader.
func NewReader(client *dlt645.Client, address string) *Reader {
	return &Reader{
		client:  client,
		address: address,
	}
}

// ReadEventSummary reads event summary for a specific event type.
func (r *Reader) ReadEventSummary(ctx context.Context, eventType Type) (*Summary, error) {
	dis, ok := eventDI[eventType]
	if !ok {
		return nil, fmt.Errorf("unknown event type: %s", eventType)
	}

	summary := &Summary{Type: eventType}

	if dis[0] != "" {
		countData, err := r.client.ReadData(ctx, r.address, dis[0])
		if err == nil && len(countData) >= 3 {
			summary.Count = int(encoding.DecodeBCD(countData[:3]))
		}
	}

	if dis[1] != "" {
		timeData, err := r.client.ReadData(ctx, r.address, dis[1])
		if err == nil && len(timeData) >= 3 {
			summary.TotalTime = time.Duration(int(encoding.DecodeBCD(timeData[:3]))) * time.Minute
		}
	}

	if dis[2] != "" {
		startData, err := r.client.ReadData(ctx, r.address, dis[2])
		if err == nil && len(startData) >= 6 {
			summary.LastStart, _ = encoding.ParseDateTime(startData[:6])
		}
	}

	if dis[3] != "" {
		endData, err := r.client.ReadData(ctx, r.address, dis[3])
		if err == nil && len(endData) >= 6 {
			summary.LastEnd, _ = encoding.ParseDateTime(endData[:6])
		}
	}

	return summary, nil
}

// ReadAllEventSummary reads all event summaries.
func (r *Reader) ReadAllEventSummary(ctx context.Context) ([]Summary, error) {
	var results []Summary

	for _, eventType := range []Type{
		TypeOverCurrent,
		TypeVoltageLoss,
		TypeFullVoltageLoss,
		TypePhaseLoss,
		TypeCurrentLoss,
		TypeVoltageReverse,
		TypeCurrentReverse,
		TypeOverVoltage,
		TypeUnderVoltage,
	} {
		summary, err := r.ReadEventSummary(ctx, eventType)
		if err != nil {
			return results, fmt.Errorf("read event %s: %w", eventType, err)
		}
		results = append(results, *summary)
	}

	return results, nil
}
