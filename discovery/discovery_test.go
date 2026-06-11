package discovery

import (
	"context"
	"testing"

	"github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/transport"
)

func TestNewDiscoverer(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	d := NewDiscoverer(client)

	if d == nil {
		t.Fatal("NewDiscoverer returned nil")
	}
	if d.client == nil {
		t.Error("discoverer client should not be nil")
	}
}

func TestDiscover_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := dlt645.NewClient(mock)
	mock.Open()
	d := NewDiscoverer(client)

	mock.SetResponse(dlt645.BuildFrame("123456789012", 0x83, nil))

	ctx := context.Background()
	addrs, err := d.Discover(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(addrs) != 1 {
		t.Fatalf("expected 1 address, got %d", len(addrs))
	}
	if addrs[0] != "123456789012" {
		t.Errorf("expected address '123456789012', got %q", addrs[0])
	}
}
