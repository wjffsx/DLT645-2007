package transport

import (
	"sync"
	"time"
)

// MockTransport implements dlt645.Transport for testing purposes.
// All exported fields should be set before use; concurrent access is
// safe due to internal mutex protection.
type MockTransport struct {
	mu        sync.Mutex
	Opened    bool
	SentData  []byte
	Response  []byte
	OpenErr   error
	SendErr   error
	RecvErr   error
	RecvDelay time.Duration
}

// NewMockTransport creates a new mock transport
func NewMockTransport() *MockTransport {
	return &MockTransport{}
}

// SetResponse sets the response data for Receive
func (m *MockTransport) SetResponse(resp []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Response = resp
}

// Open simulates opening the transport connection
func (m *MockTransport) Open() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.OpenErr != nil {
		return m.OpenErr
	}
	m.Opened = true
	return nil
}

// Close simulates closing the transport connection
func (m *MockTransport) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Opened = false
	return nil
}

// Send simulates sending raw frame bytes
func (m *MockTransport) Send(frame []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SendErr != nil {
		return m.SendErr
	}
	m.SentData = make([]byte, len(frame))
	copy(m.SentData, frame)
	return nil
}

// Receive simulates receiving raw response bytes with timeout
func (m *MockTransport) Receive(timeout time.Duration) ([]byte, error) {
	m.mu.Lock()
	recvErr := m.RecvErr
	recvDelay := m.RecvDelay
	resp := m.Response
	m.mu.Unlock()

	if recvErr != nil {
		return nil, recvErr
	}

	if recvDelay > 0 {
		time.Sleep(recvDelay)
	}

	if resp == nil {
		return nil, nil
	}

	result := make([]byte, len(resp))
	copy(result, resp)
	return result, nil
}

// IsOpen returns whether the mock transport is open
func (m *MockTransport) IsOpen() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Opened
}
