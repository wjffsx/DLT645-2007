package dlt645

import (
	"context"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// ClientConfig holds client configuration.
type ClientConfig struct {
	Timeout    time.Duration
	RetryCount int
	FrameDelay time.Duration
}

// DefaultClientConfig returns default client configuration.
func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		Timeout:    5 * time.Second,
		RetryCount: 3,
		FrameDelay: 50 * time.Millisecond,
	}
}

// ClientOption is a function that configures ClientConfig.
type ClientOption func(*ClientConfig)

// WithTimeout sets the communication timeout.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *ClientConfig) {
		c.Timeout = timeout
	}
}

// WithRetryCount sets the retry count.
func WithRetryCount(count int) ClientOption {
	return func(c *ClientConfig) {
		c.RetryCount = count
	}
}

// WithFrameDelay sets the delay between frames.
func WithFrameDelay(delay time.Duration) ClientOption {
	return func(c *ClientConfig) {
		c.FrameDelay = delay
	}
}

// CommStats holds communication statistics.
type CommStats struct {
	TotalRequests   int64
	SuccessRequests int64
	FailedRequests  int64
	TimeoutRequests int64
	AvgLatency      time.Duration
	LastLatency     time.Duration
}

// Client is the DLT645-2007 protocol client.
type Client struct {
	mu        sync.Mutex
	transport Transport
	config    ClientConfig
	closed    bool
	stats     CommStats
	lastReq   []byte
	lastResp  []byte
}

// NewClient creates a new DLT645 client.
func NewClient(tp Transport, opts ...ClientOption) *Client {
	cfg := DefaultClientConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	return &Client{
		transport: tp,
		config:    cfg,
	}
}

// Close closes the client and underlying transport.
func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	transport := c.transport
	c.mu.Unlock()
	return transport.Close()
}

// ReadData reads data from meter (control code 0x01).
// addr: 12-digit BCD address string
// di: 8-digit hex data identifier string
// Returns: decrypted data field (without DI prefix)
func (c *Client) ReadData(ctx context.Context, addr string, di string) ([]byte, error) {
	diBytes, err := parseDI(di)
	if err != nil {
		return nil, err
	}

	data := diBytes
	pf, err := c.Transmit(ctx, addr, byte(FrameTypeReadData), data)
	if err != nil {
		return nil, err
	}

	if len(pf.DataField) <= 4 {
		return nil, fmt.Errorf("dlt645: response data too short")
	}

	return pf.DataField[4:], nil
}

// BatchReadResult holds the result of a single DI read in a batch operation.
type BatchReadResult struct {
	DI   string
	Data []byte
	Err  error
}

// ReadDataBatch reads multiple DIs from the meter in a single batch operation.
// All DIs are sent sequentially to the same meter address while holding the
// transport lock, reducing serial arbitration overhead.
// Returns results in the same order as the input DIs.
func (c *Client) ReadDataBatch(ctx context.Context, addr string, dis []string) []BatchReadResult {
	results := make([]BatchReadResult, len(dis))

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed || !c.transport.IsOpen() {
		for i := range dis {
			results[i] = BatchReadResult{DI: dis[i], Err: ErrNotConnected}
		}
		return results
	}

	for i, di := range dis {
		diBytes, err := parseDI(di)
		if err != nil {
			results[i] = BatchReadResult{DI: di, Err: err}
			continue
		}

		data := diBytes
		frame := BuildFrame(addr, byte(FrameTypeReadData), data)

		c.lastReq = make([]byte, len(frame))
		copy(c.lastReq, frame)

		var lastErr error
		var pf *ParsedFrame
		for attempt := 0; attempt <= c.config.RetryCount; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					results[i] = BatchReadResult{DI: di, Err: ErrTimeout}
					goto nextDI
				case <-time.After(c.config.FrameDelay):
				}
			}

			start := time.Now()

			if err := c.transport.Send(frame); err != nil {
				lastErr = err
				continue
			}

			recvCh := make(chan receiveResult, 1)
			go func() {
				resp, err := c.transport.Receive(c.config.Timeout)
				recvCh <- receiveResult{resp, err}
			}()

			select {
			case <-ctx.Done():
				c.recordStatsUnlocked(statTimeout, 0)
				results[i] = BatchReadResult{DI: di, Err: ErrTimeout}
				goto nextDI
			case r := <-recvCh:
				if r.err != nil {
					lastErr = r.err
					continue
				}

				latency := time.Since(start)

				c.lastResp = make([]byte, len(r.resp))
				copy(c.lastResp, r.resp)

				pf, err = ParseFrameEnhanced(r.resp)
				if err != nil {
					c.recordStatsUnlocked(statFailed, latency)
					lastErr = err
					continue
				}

				if !pf.IsResponse {
					c.recordStatsUnlocked(statFailed, latency)
					lastErr = fmt.Errorf("dlt645: not a response frame")
					continue
				}

				if pf.HasError {
					c.recordStatsUnlocked(statFailed, latency)
					errCode := byte(0)
					if len(pf.DataField) > 0 {
						errCode = pf.DataField[0]
					}
					lastErr = NewMeterError(errCode)
					continue
				}

				c.recordStatsUnlocked(statSuccess, latency)
				break
			}
		}

		if lastErr != nil {
			c.recordStatsUnlocked(statFailed, 0)
			results[i] = BatchReadResult{DI: di, Err: lastErr}
			goto nextDI
		}

		if pf == nil || len(pf.DataField) <= 4 {
			results[i] = BatchReadResult{DI: di, Err: fmt.Errorf("dlt645: response data too short")}
			goto nextDI
		}

		results[i] = BatchReadResult{DI: di, Data: pf.DataField[4:]}
	nextDI:
	}

	return results
}

// ReadSubsequent reads subsequent data (control code 0x02).
// seq: sequence number for subsequent reads
// Returns: data, hasMore, error
func (c *Client) ReadSubsequent(ctx context.Context, addr string, di string, seq int) ([]byte, bool, error) {
	diBytes, err := parseDI(di)
	if err != nil {
		return nil, false, err
	}

	data := append(diBytes, byte(seq))
	pf, err := c.Transmit(ctx, addr, byte(FrameTypeReadSubsequent), data)
	if err != nil {
		return nil, false, err
	}

	if len(pf.DataField) <= 4 {
		return nil, pf.HasMore, fmt.Errorf("dlt645: response data too short")
	}

	return pf.DataField[4:], pf.HasMore, nil
}

// ReadAddress reads meter communication address (control code 0x03).
// Uses wildcard address to discover.
func (c *Client) ReadAddress(ctx context.Context) (string, error) {
	pf, err := c.Transmit(ctx, WildcardAddress, byte(FrameTypeReadAddress), nil)
	if err != nil {
		return "", err
	}
	return pf.Address, nil
}

// WriteData writes data to meter (control code 0x04).
func (c *Client) WriteData(ctx context.Context, addr string, di string, data []byte) error {
	diBytes, err := parseDI(di)
	if err != nil {
		return err
	}

	reqData := append(diBytes, data...)
	_, err = c.Transmit(ctx, addr, byte(FrameTypeWriteData), reqData)
	return err
}

// Freeze sends freeze command (control code 0x06).
func (c *Client) Freeze(ctx context.Context, addr string, freezeType byte, freezeTime []byte) error {
	data := append([]byte{freezeType}, freezeTime...)
	_, err := c.Transmit(ctx, addr, byte(FrameTypeFreeze), data)
	return err
}

// BroadcastTimeSync broadcasts time synchronization (control code 0x08).
// No response expected for broadcast.
func (c *Client) BroadcastTimeSync(ctx context.Context, dt time.Time) error {
	c.mu.Lock()
	if c.closed || !c.transport.IsOpen() {
		c.mu.Unlock()
		return ErrNotConnected
	}

	timeData := formatBroadcastTime(dt)
	frame := BuildFrame(WildcardAddress, byte(FrameTypeBroadcastTime), timeData)

	c.lastReq = make([]byte, len(frame))
	copy(c.lastReq, frame)
	c.mu.Unlock()

	if err := c.transport.Send(frame); err != nil {
		c.recordStats(statFailed, 0)
		return err
	}

	c.recordStats(statSuccess, 0)
	return nil
}

// ReadBlock reads block data (control code 0x09).
// Returns: data, hasMore, error
func (c *Client) ReadBlock(ctx context.Context, addr string, di string, seq int) ([]byte, bool, error) {
	diBytes, err := parseDI(di)
	if err != nil {
		return nil, false, err
	}

	data := append(diBytes, byte(seq))
	pf, err := c.Transmit(ctx, addr, byte(FrameTypeReadBlock), data)
	if err != nil {
		return nil, false, err
	}

	if len(pf.DataField) <= 4 {
		return nil, pf.HasMore, fmt.Errorf("dlt645: response data too short")
	}

	return pf.DataField[4:], pf.HasMore, nil
}

// ChangeBaudRate changes the communication baud rate (control code 0x07).
// baudRateCode: 0x00=600, 0x01=1200, 0x02=2400, 0x03=4800, 0x04=9600, 0x05=19200
func (c *Client) ChangeBaudRate(ctx context.Context, addr string, baudRateCode byte) error {
	data := []byte{baudRateCode}
	_, err := c.Transmit(ctx, addr, byte(FrameTypeChangeBaudRate), data)
	return err
}

// WriteAddress writes a new communication address to the meter (control code 0x0A).
// newAddr: 12-digit BCD address string
func (c *Client) WriteAddress(ctx context.Context, addr string, newAddr string) error {
	newAddrBytes, err := AddressToBCD(newAddr)
	if err != nil {
		return fmt.Errorf("invalid new address: %w", err)
	}
	_, err = c.Transmit(ctx, addr, byte(FrameTypeWriteAddress), newAddrBytes)
	return err
}

// WriteFreezePeriod writes the freeze period configuration (control code 0x0B).
// periodType: freeze type, periodData: period configuration bytes
func (c *Client) WriteFreezePeriod(ctx context.Context, addr string, periodType byte, periodData []byte) error {
	data := append([]byte{periodType}, periodData...)
	_, err := c.Transmit(ctx, addr, byte(FrameTypeWriteFreezePeriod), data)
	return err
}

// WriteDemandClearTime writes the demand clear time (control code 0x0C).
// clearTime: 6-byte BCD time
func (c *Client) WriteDemandClearTime(ctx context.Context, addr string, clearTime []byte) error {
	if len(clearTime) != 6 {
		return fmt.Errorf("clearTime must be 6 bytes, got %d", len(clearTime))
	}
	_, err := c.Transmit(ctx, addr, byte(FrameTypeWriteDemandClear), clearTime)
	return err
}

// WriteEventClear clears event records (control code 0x0D).
// eventType: event type code
func (c *Client) WriteEventClear(ctx context.Context, addr string, eventType byte) error {
	data := []byte{eventType}
	_, err := c.Transmit(ctx, addr, byte(FrameTypeWriteEventClear), data)
	return err
}

// WriteProfileStartTime writes the load profile start time (control code 0x0E).
// startTime: 6-byte BCD time
func (c *Client) WriteProfileStartTime(ctx context.Context, addr string, startTime []byte) error {
	if len(startTime) != 6 {
		return fmt.Errorf("startTime must be 6 bytes, got %d", len(startTime))
	}
	_, err := c.Transmit(ctx, addr, byte(FrameTypeWriteProfileStart), startTime)
	return err
}

// Stats returns communication statistics.
func (c *Client) Stats() *CommStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return &CommStats{
		TotalRequests:   c.stats.TotalRequests,
		SuccessRequests: c.stats.SuccessRequests,
		FailedRequests:  c.stats.FailedRequests,
		TimeoutRequests: c.stats.TimeoutRequests,
		AvgLatency:      c.stats.AvgLatency,
		LastLatency:     c.stats.LastLatency,
	}
}

// LastRequest returns the last request frame bytes.
func (c *Client) LastRequest() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastReq == nil {
		return nil
	}
	result := make([]byte, len(c.lastReq))
	copy(result, c.lastReq)
	return result
}

// LastResponse returns the last response frame bytes.
func (c *Client) LastResponse() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastResp == nil {
		return nil
	}
	result := make([]byte, len(c.lastResp))
	copy(result, c.lastResp)
	return result
}

// Transmit sends a request frame and waits for the response with retry logic.
// This is the core engine method used by all sub-packages for protocol communication.
func (c *Client) Transmit(ctx context.Context, addr string, control byte, data []byte) (*ParsedFrame, error) {
	c.mu.Lock()
	if c.closed || !c.transport.IsOpen() {
		c.mu.Unlock()
		return nil, ErrNotConnected
	}
	c.mu.Unlock()

	frame := BuildFrame(addr, control, data)

	c.mu.Lock()
	c.lastReq = make([]byte, len(frame))
	copy(c.lastReq, frame)
	c.mu.Unlock()

	var lastErr error
	for attempt := 0; attempt <= c.config.RetryCount; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				c.recordStats(statTimeout, 0)
				return nil, ErrTimeout
			case <-time.After(c.config.FrameDelay):
			}
		}

		start := time.Now()

		if err := c.transport.Send(frame); err != nil {
			lastErr = err
			continue
		}

		recvCh := make(chan receiveResult, 1)
		go func() {
			resp, err := c.transport.Receive(c.config.Timeout)
			recvCh <- receiveResult{resp, err}
		}()

		select {
		case <-ctx.Done():
			c.recordStats(statTimeout, 0)
			return nil, ErrTimeout
		case r := <-recvCh:
			if r.err != nil {
				lastErr = r.err
				continue
			}

			latency := time.Since(start)

			c.mu.Lock()
			c.lastResp = make([]byte, len(r.resp))
			copy(c.lastResp, r.resp)
			c.mu.Unlock()

			pf, err := ParseFrameEnhanced(r.resp)
			if err != nil {
				c.recordStats(statFailed, latency)
				return nil, err
			}

			if !pf.IsResponse {
				c.recordStats(statFailed, latency)
				return nil, fmt.Errorf("dlt645: not a response frame")
			}

			if pf.HasError {
				c.recordStats(statFailed, latency)
				errCode := byte(0)
				if len(pf.DataField) > 0 {
					errCode = pf.DataField[0]
				}
				return nil, NewMeterError(errCode)
			}

			c.recordStats(statSuccess, latency)
			return pf, nil
		}
	}

	c.recordStats(statFailed, 0)
	return nil, lastErr
}

type statType int

const (
	statSuccess statType = iota
	statFailed
	statTimeout
)

type receiveResult struct {
	resp []byte
	err  error
}

// recordStats updates communication statistics atomically.
func (c *Client) recordStats(t statType, latency time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recordStatsUnlocked(t, latency)
}

func (c *Client) recordStatsUnlocked(t statType, latency time.Duration) {
	c.stats.TotalRequests++
	switch t {
	case statSuccess:
		c.stats.SuccessRequests++
		c.stats.LastLatency = latency
		c.updateAvgLatency(latency)
	case statFailed:
		c.stats.FailedRequests++
		c.stats.LastLatency = latency
		c.updateAvgLatency(latency)
	case statTimeout:
		c.stats.TimeoutRequests++
		c.stats.FailedRequests++
	}
}

// updateAvgLatency updates the average latency. Must be called with lock held.
func (c *Client) updateAvgLatency(latency time.Duration) {
	if c.stats.SuccessRequests == 0 {
		c.stats.AvgLatency = latency
		return
	}
	total := c.stats.AvgLatency * time.Duration(c.stats.SuccessRequests)
	c.stats.AvgLatency = (total + latency) / time.Duration(c.stats.SuccessRequests+1)
}

// parseDI converts an 8-digit hex string to 4 bytes.
func parseDI(code string) ([]byte, error) {
	if len(code) != 8 {
		return nil, fmt.Errorf("%w: %s", ErrInvalidDILength, code)
	}
	b, err := hex.DecodeString(code)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidHexChar, code)
	}
	return b, nil
}
