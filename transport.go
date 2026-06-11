package dlt645

import "time"

// Transport defines the interface for DLT645 transport layer.
//
// Implementations include:
//   - transport.SerialTransport (serial port via go.bug.st/serial)
//   - transport.MockTransport (in-memory, for testing)
//
// This interface is defined in the root package so that the core Client engine
// can depend on an interface rather than a concrete implementation, keeping
// the root package free of external dependencies.
type Transport interface {
	// Open opens the transport connection.
	Open() error

	// Close closes the transport connection.
	Close() error

	// Send sends raw frame bytes.
	Send(frame []byte) error

	// Receive receives raw response bytes with timeout.
	Receive(timeout time.Duration) ([]byte, error)

	// IsOpen returns whether the transport is open.
	IsOpen() bool
}
