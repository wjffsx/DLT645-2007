package discovery

import (
	"context"
	"fmt"

	"github.com/wjffsx/DLT645-2007"
)

// Discoverer discovers meter addresses on the bus.
type Discoverer struct {
	client *dlt645.Client
}

// NewDiscoverer creates a new meter discoverer.
func NewDiscoverer(client *dlt645.Client) *Discoverer {
	return &Discoverer{
		client: client,
	}
}

// Discover discovers the meter address using control code 0x03 (read address).
// Returns the meter address discovered on the bus. For single-meter buses,
// this will return the meter's address. For multi-meter buses, returns the
// one that responds first.
func (d *Discoverer) Discover(ctx context.Context) ([]string, error) {
	addr, err := d.client.ReadAddress(ctx)
	if err != nil {
		return nil, err
	}
	if addr == "" {
		return nil, fmt.Errorf("no meters discovered")
	}
	return []string{addr}, nil
}

// DiscoverAll attempts to discover all meters by scanning a range of addresses.
// It probes each address in [start, end] by sending a read data request with
// a known DI code, and collects responsive meters.
// NOTE: Scanning a large range is SLOW. Each non-responsive address waits for
// the client timeout (default 5s). For a range of N addresses, worst-case time
// is N x timeout. Keep ranges small (e.g., 100 addresses) or use a short timeout.
func (d *Discoverer) DiscoverAll(ctx context.Context, start, end string) ([]string, error) {
	if err := dlt645.ValidateAddress(start); err != nil {
		return nil, fmt.Errorf("invalid start address: %w", err)
	}
	if err := dlt645.ValidateAddress(end); err != nil {
		return nil, fmt.Errorf("invalid end address: %w", err)
	}

	seen := make(map[string]bool)

	// Use a known DI code (A相电压) to probe each address
	probeDI := "02010100"

	for addr := nextAddr(start); addr != "" && addr <= end; addr = nextAddr(addr) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		_, err := d.client.ReadData(ctx, addr, probeDI)
		if err == nil && !seen[addr] {
			seen[addr] = true
		}
	}

	if len(seen) == 0 {
		return nil, fmt.Errorf("no meters discovered in range [%s, %s]", start, end)
	}

	result := make([]string, 0, len(seen))
	for a := range seen {
		result = append(result, a)
	}
	return result, nil
}

// nextAddr increments a 12-digit BCD address string by 1.
func nextAddr(addr string) string {
	if len(addr) != 12 {
		return ""
	}
	b := []byte(addr)
	for i := 11; i >= 0; i-- {
		if b[i] < '9' {
			b[i]++
			return string(b)
		}
		b[i] = '0'
	}
	return ""
}
