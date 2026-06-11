package demand

import (
	"context"
	"fmt"
	"time"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/encoding"
)

// Data represents demand data.
type Data struct {
	PeriodType  string
	DemandValue float64
	OccurTime   time.Time
}

// Reader reads demand data from a meter.
type Reader struct {
	client  *dlt645.Client
	address string
}

// NewReader creates a new demand data reader.
func NewReader(client *dlt645.Client, address string) *Reader {
	return &Reader{
		client:  client,
		address: address,
	}
}

// periodTypeToDI maps period type strings to DI codes for demand values and occurrence times.
var periodTypeToDI = map[string]struct {
	valueDI string
	timeDI  string
}{
	"total":  {valueDI: "01010000", timeDI: "01010001"},
	"tip":    {valueDI: "01010100", timeDI: "01010101"},
	"peak":   {valueDI: "01010200", timeDI: "01010201"},
	"flat":   {valueDI: "01010300", timeDI: "01010301"},
	"valley": {valueDI: "01010400", timeDI: "01010401"},
}

// ReadCurrentDemand reads current maximum demand for a period type.
func (r *Reader) ReadCurrentDemand(ctx context.Context, periodType string) (*Data, error) {
	di, ok := periodTypeToDI[periodType]
	if !ok {
		return nil, fmt.Errorf("unknown period type: %s", periodType)
	}

	valueData, err := r.client.ReadData(ctx, r.address, di.valueDI)
	if err != nil {
		return nil, fmt.Errorf("read demand value %s: %w", di.valueDI, err)
	}

	if len(valueData) < 3 {
		return nil, fmt.Errorf("demand value data too short: %d bytes", len(valueData))
	}

	demandValue := encoding.ParseValue(valueData[:3], 4)

	var occurTime time.Time
	timeData, err := r.client.ReadData(ctx, r.address, di.timeDI)
	if err == nil && len(timeData) >= 4 {
		occurTime, _ = encoding.ParseDateTime(append(timeData[:4], make([]byte, 3)...))
	}

	return &Data{
		PeriodType:  periodType,
		DemandValue: demandValue,
		OccurTime:   occurTime,
	}, nil
}

// ReadAllCurrentDemand reads all current demand data.
func (r *Reader) ReadAllCurrentDemand(ctx context.Context) ([]*Data, error) {
	periodTypes := []string{"total", "tip", "peak", "flat", "valley"}
	var results []*Data

	for _, pt := range periodTypes {
		data, err := r.ReadCurrentDemand(ctx, pt)
		if err != nil {
			return results, fmt.Errorf("read demand for %s: %w", pt, err)
		}
		results = append(results, data)
	}

	return results, nil
}
