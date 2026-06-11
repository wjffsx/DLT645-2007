package transport

import "time"

// Option is a function that configures SerialConfig
type Option func(*SerialConfig)

// SerialConfig holds serial port configuration
type SerialConfig struct {
	PortName string
	BaudRate int
	DataBits int
	Parity   string // "N", "O", "E", "M", "S"
	StopBits int    // 1, 15, 2
	Timeout  time.Duration
}

// DefaultSerialConfig returns default serial configuration
func DefaultSerialConfig() SerialConfig {
	return SerialConfig{
		PortName: "COM1",
		BaudRate: 2400,
		DataBits: 8,
		Parity:   "E",
		StopBits: 1,
		Timeout:  3 * time.Second,
	}
}

// WithPortName sets the port name
func WithPortName(name string) Option {
	return func(c *SerialConfig) {
		c.PortName = name
	}
}

// WithBaudRate sets the baud rate
func WithBaudRate(rate int) Option {
	return func(c *SerialConfig) {
		c.BaudRate = rate
	}
}

// WithTimeout sets the timeout
func WithTimeout(timeout time.Duration) Option {
	return func(c *SerialConfig) {
		c.Timeout = timeout
	}
}

// ApplyOptions applies options to config
func (c *SerialConfig) ApplyOptions(opts ...Option) {
	for _, opt := range opts {
		opt(c)
	}
}
