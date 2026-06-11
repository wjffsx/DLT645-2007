package dlt645

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wjffsx/DLT645-2007/transport"
)

const testAddr = "000000001234"

// buildMockResponse builds a valid response frame for testing.
func buildMockResponse(addr string, reqControl byte, data []byte) []byte {
	hasMore := false
	respControl := BuildResponseControl(reqControl, hasMore, false)
	return BuildFrame(addr, respControl, data)
}

// buildMockResponseMore builds a response frame with hasMore flag.
func buildMockResponseMore(addr string, reqControl byte, data []byte) []byte {
	respControl := BuildResponseControl(reqControl, true, false)
	return BuildFrame(addr, respControl, data)
}

// buildMockErrorResponse builds an error response frame.
func buildMockErrorResponse(addr string, reqControl byte, errCode byte) []byte {
	respControl := BuildResponseControl(reqControl, false, true)
	return BuildFrame(addr, respControl, []byte{errCode})
}

func newTestClient(mock *transport.MockTransport, opts ...ClientOption) *Client {
	mock.Open()
	return NewClient(mock, opts...)
}

func TestNewClient_DefaultConfig(t *testing.T) {
	mock := transport.NewMockTransport()
	client := NewClient(mock)

	if client.config.Timeout != 5*time.Second {
		t.Errorf("expected default timeout 5s, got %v", client.config.Timeout)
	}
	if client.config.RetryCount != 3 {
		t.Errorf("expected default retry count 3, got %d", client.config.RetryCount)
	}
	if client.config.FrameDelay != 50*time.Millisecond {
		t.Errorf("expected default frame delay 50ms, got %v", client.config.FrameDelay)
	}
}

func TestNewClient_WithOptions(t *testing.T) {
	mock := transport.NewMockTransport()
	client := NewClient(mock,
		WithTimeout(10*time.Second),
		WithRetryCount(5),
		WithFrameDelay(100*time.Millisecond),
	)

	if client.config.Timeout != 10*time.Second {
		t.Errorf("expected timeout 10s, got %v", client.config.Timeout)
	}
	if client.config.RetryCount != 5 {
		t.Errorf("expected retry count 5, got %d", client.config.RetryCount)
	}
	if client.config.FrameDelay != 100*time.Millisecond {
		t.Errorf("expected frame delay 100ms, got %v", client.config.FrameDelay)
	}
}

func TestReadData_Success(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "02010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0x12, 0x34, 0x56, 0x78}...)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeReadData), respData))

	ctx := context.Background()
	data, err := client.ReadData(ctx, testAddr, di)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []byte{0x12, 0x34, 0x56, 0x78}
	if len(data) != len(expected) {
		t.Fatalf("expected %d bytes, got %d", len(expected), len(data))
	}
	for i, b := range expected {
		if data[i] != b {
			t.Errorf("byte %d: expected 0x%02X, got 0x%02X", i, b, data[i])
		}
	}
}

func TestReadData_MeterError(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	mock.SetResponse(buildMockErrorResponse(testAddr, byte(FrameTypeReadData), 0x03))

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, "02010000")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrMeterError) {
		t.Errorf("expected ErrMeterError, got %v", err)
	}
}

func TestReadData_InvalidDI(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock)
	defer client.Close()

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, "123")
	if err == nil {
		t.Fatal("expected error for invalid DI, got nil")
	}
	if !errors.Is(err, ErrInvalidDILength) {
		t.Errorf("expected ErrInvalidDILength, got %v", err)
	}
}

func TestReadData_NotConnected(t *testing.T) {
	mock := transport.NewMockTransport()
	client := NewClient(mock)
	defer client.Close()

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, "02010000")
	if !errors.Is(err, ErrNotConnected) {
		t.Errorf("expected ErrNotConnected, got %v", err)
	}
}

func TestReadSubsequent_HasMore(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "02010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0xAA, 0xBB}...)
	mock.SetResponse(buildMockResponseMore(testAddr, byte(FrameTypeReadSubsequent), respData))

	ctx := context.Background()
	data, hasMore, err := client.ReadSubsequent(ctx, testAddr, di, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasMore {
		t.Error("expected hasMore=true")
	}
	if len(data) != 2 {
		t.Errorf("expected 2 bytes, got %d", len(data))
	}
}

func TestReadSubsequent_NoMore(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "02010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0xCC}...)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeReadSubsequent), respData))

	ctx := context.Background()
	data, hasMore, err := client.ReadSubsequent(ctx, testAddr, di, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hasMore {
		t.Error("expected hasMore=false")
	}
	if len(data) != 1 {
		t.Errorf("expected 1 byte, got %d", len(data))
	}
}

func TestReadAddress(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeReadAddress), nil))

	ctx := context.Background()
	addr, err := client.ReadAddress(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != testAddr {
		t.Errorf("expected address %s, got %s", testAddr, addr)
	}
}

func TestWriteData(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "04000100"
	diBytes, _ := parseDI(di)
	respData := diBytes
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeWriteData), respData))

	ctx := context.Background()
	err := client.WriteData(ctx, testAddr, di, []byte{0x56, 0x78})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFreeze(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	freezeData := append([]byte{0x01}, []byte{0x11, 0x22, 0x33}...)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeFreeze), freezeData))

	ctx := context.Background()
	err := client.Freeze(ctx, testAddr, 0x01, []byte{0x11, 0x22, 0x33})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBroadcastTimeSync(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock)
	defer client.Close()

	ctx := context.Background()
	dt := time.Date(2024, 6, 15, 14, 30, 25, 0, time.Local)
	err := client.BroadcastTimeSync(ctx, dt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.SentData == nil {
		t.Fatal("expected sent data, got nil")
	}

	stats := client.Stats()
	if stats.TotalRequests != 1 {
		t.Errorf("expected 1 total request, got %d", stats.TotalRequests)
	}
	if stats.SuccessRequests != 1 {
		t.Errorf("expected 1 success request, got %d", stats.SuccessRequests)
	}
}

func TestBroadcastTimeSync_NotConnected(t *testing.T) {
	mock := transport.NewMockTransport()
	client := NewClient(mock)
	defer client.Close()

	ctx := context.Background()
	dt := time.Now()
	err := client.BroadcastTimeSync(ctx, dt)
	if !errors.Is(err, ErrNotConnected) {
		t.Errorf("expected ErrNotConnected, got %v", err)
	}
}

func TestReadBlock(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "03010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0xDD, 0xEE, 0xFF}...)
	mock.SetResponse(buildMockResponseMore(testAddr, byte(FrameTypeReadBlock), respData))

	ctx := context.Background()
	data, hasMore, err := client.ReadBlock(ctx, testAddr, di, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasMore {
		t.Error("expected hasMore=true")
	}
	if len(data) != 3 {
		t.Errorf("expected 3 bytes, got %d", len(data))
	}
}

func TestStats_Tracking(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "02010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0x12}...)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeReadData), respData))

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, di)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stats := client.Stats()
	if stats.TotalRequests != 1 {
		t.Errorf("expected 1 total request, got %d", stats.TotalRequests)
	}
	if stats.SuccessRequests != 1 {
		t.Errorf("expected 1 success request, got %d", stats.SuccessRequests)
	}
	if stats.FailedRequests != 0 {
		t.Errorf("expected 0 failed requests, got %d", stats.FailedRequests)
	}
	if stats.LastLatency < 0 {
		t.Error("expected non-negative last latency")
	}

	mock.SetResponse(buildMockErrorResponse(testAddr, byte(FrameTypeReadData), 0x01))
	_, err = client.ReadData(ctx, testAddr, di)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	stats = client.Stats()
	if stats.TotalRequests != 2 {
		t.Errorf("expected 2 total requests, got %d", stats.TotalRequests)
	}
	if stats.FailedRequests != 1 {
		t.Errorf("expected 1 failed request, got %d", stats.FailedRequests)
	}
}

func TestTimeout_Context(t *testing.T) {
	mock := transport.NewMockTransport()
	mock.RecvDelay = 5 * time.Second
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	di := "02010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0x12}...)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeReadData), respData))

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.ReadData(ctx, testAddr, di)
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("expected ErrTimeout, got %v", err)
	}

	stats := client.Stats()
	if stats.TimeoutRequests != 1 {
		t.Errorf("expected 1 timeout request, got %d", stats.TimeoutRequests)
	}
}

func TestLastRequestResponse(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	if client.LastRequest() != nil {
		t.Error("expected nil last request before any operation")
	}
	if client.LastResponse() != nil {
		t.Error("expected nil last response before any operation")
	}

	di := "02010000"
	diBytes, _ := parseDI(di)
	respData := append(diBytes, []byte{0x12}...)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeReadData), respData))

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, di)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.LastRequest() == nil {
		t.Error("expected non-nil last request")
	}
	if client.LastResponse() == nil {
		t.Error("expected non-nil last response")
	}
}

func TestClient_Close(t *testing.T) {
	mock := transport.NewMockTransport()
	mock.Open()
	client := NewClient(mock)

	if !mock.IsOpen() {
		t.Error("expected mock to be open")
	}

	err := client.Close()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.IsOpen() {
		t.Error("expected mock to be closed")
	}
}

func TestReadData_RetryOnSendError(t *testing.T) {
	mock := transport.NewMockTransport()
	mock.Open()
	client := NewClient(mock, WithRetryCount(1), WithFrameDelay(0))
	defer client.Close()

	mock.SendErr = errors.New("send failed")

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, "02010000")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	stats := client.Stats()
	if stats.TotalRequests != 1 {
		t.Errorf("expected 1 total request, got %d", stats.TotalRequests)
	}
	if stats.FailedRequests != 1 {
		t.Errorf("expected 1 failed request, got %d", stats.FailedRequests)
	}
}

func TestReadData_ReceiveError(t *testing.T) {
	mock := transport.NewMockTransport()
	mock.Open()
	client := NewClient(mock, WithRetryCount(0), WithFrameDelay(0))
	defer client.Close()

	mock.RecvErr = errors.New("receive failed")

	ctx := context.Background()
	_, err := client.ReadData(ctx, testAddr, "02010000")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	stats := client.Stats()
	if stats.FailedRequests != 1 {
		t.Errorf("expected 1 failed request, got %d", stats.FailedRequests)
	}
}

func TestDefaultClientConfig(t *testing.T) {
	cfg := DefaultClientConfig()
	if cfg.Timeout != 5*time.Second {
		t.Errorf("expected timeout 5s, got %v", cfg.Timeout)
	}
	if cfg.RetryCount != 3 {
		t.Errorf("expected retry count 3, got %d", cfg.RetryCount)
	}
	if cfg.FrameDelay != 50*time.Millisecond {
		t.Errorf("expected frame delay 50ms, got %v", cfg.FrameDelay)
	}
}

func TestClientChangeBaudRate(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeChangeBaudRate), []byte{0x04}))

	ctx := context.Background()
	err := client.ChangeBaudRate(ctx, testAddr, 0x04)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientWriteAddress(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	newAddr := "000000005678"
	newAddrBytes, _ := AddressToBCD(newAddr)
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeWriteAddress), newAddrBytes))

	ctx := context.Background()
	err := client.WriteAddress(ctx, testAddr, newAddr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientWriteAddress_InvalidAddress(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	ctx := context.Background()
	err := client.WriteAddress(ctx, testAddr, "invalid")
	if err == nil {
		t.Fatal("expected error for invalid address, got nil")
	}
}

func TestClientWriteFreezePeriod(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	periodData := []byte{0x01, 0x02}
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeWriteFreezePeriod), append([]byte{0x01}, periodData...)))

	ctx := context.Background()
	err := client.WriteFreezePeriod(ctx, testAddr, 0x01, periodData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientWriteDemandClearTime(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	clearTime := []byte{0x00, 0x00, 0x00, 0x01, 0x01, 0x01}
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeWriteDemandClear), clearTime))

	ctx := context.Background()
	err := client.WriteDemandClearTime(ctx, testAddr, clearTime)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientWriteDemandClearTime_InvalidLength(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	ctx := context.Background()
	err := client.WriteDemandClearTime(ctx, testAddr, []byte{0x01, 0x02})
	if err == nil {
		t.Fatal("expected error for invalid length, got nil")
	}
}

func TestClientWriteEventClear(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeWriteEventClear), []byte{0x01}))

	ctx := context.Background()
	err := client.WriteEventClear(ctx, testAddr, 0x01)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientWriteProfileStartTime(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	startTime := []byte{0x00, 0x00, 0x00, 0x01, 0x01, 0x01}
	mock.SetResponse(buildMockResponse(testAddr, byte(FrameTypeWriteProfileStart), startTime))

	ctx := context.Background()
	err := client.WriteProfileStartTime(ctx, testAddr, startTime)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientWriteProfileStartTime_InvalidLength(t *testing.T) {
	mock := transport.NewMockTransport()
	client := newTestClient(mock, WithFrameDelay(0))
	defer client.Close()

	ctx := context.Background()
	err := client.WriteProfileStartTime(ctx, testAddr, []byte{0x01, 0x02})
	if err == nil {
		t.Fatal("expected error for invalid length, got nil")
	}
}
