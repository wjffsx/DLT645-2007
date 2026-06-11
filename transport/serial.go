package transport

import (
	"fmt"
	"time"

	"go.bug.st/serial"
)

// SerialTransport implements dlt645.Transport using serial port
type SerialTransport struct {
	config SerialConfig
	port   serial.Port
	open   bool
}

// NewSerial creates a new serial transport
func NewSerial(config SerialConfig) (*SerialTransport, error) {
	return &SerialTransport{
		config: config,
	}, nil
}

// Open opens the serial port connection
func (s *SerialTransport) Open() error {
	mode := &serial.Mode{
		BaudRate: s.config.BaudRate,
		DataBits: s.config.DataBits,
		Parity:   parityStringToSerial(s.config.Parity),
		StopBits: stopBitsIntToSerial(s.config.StopBits),
	}

	port, err := serial.Open(s.config.PortName, mode)
	if err != nil {
		return fmt.Errorf("failed to open serial port %s: %w", s.config.PortName, err)
	}

	s.port = port
	s.open = true
	return nil
}

// Close closes the serial port connection
func (s *SerialTransport) Close() error {
	if !s.open || s.port == nil {
		return nil
	}

	err := s.port.Close()
	s.open = false
	s.port = nil
	return err
}

// Send sends raw frame bytes through the serial port
func (s *SerialTransport) Send(frame []byte) error {
	if !s.open || s.port == nil {
		return fmt.Errorf("serial port is not open")
	}

	// Clear input/output buffers before sending
	s.port.ResetInputBuffer()
	s.port.ResetOutputBuffer()

	_, err := s.port.Write(frame)
	if err != nil {
		return fmt.Errorf("failed to send frame: %w", err)
	}

	return nil
}

// Receive receives raw response bytes with timeout
func (s *SerialTransport) Receive(timeout time.Duration) ([]byte, error) {
	if !s.open || s.port == nil {
		return nil, fmt.Errorf("serial port is not open")
	}

	// Set read timeout on the port
	err := s.port.SetReadTimeout(timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to set read timeout: %w", err)
	}

	buf := make([]byte, 256)
	var result []byte

	for {
		n, err := s.port.Read(buf)
		if err != nil {
			return result, fmt.Errorf("failed to read from serial port: %w", err)
		}
		if n == 0 {
			// Timeout reached with no data
			if len(result) == 0 {
				return nil, fmt.Errorf("read timeout: no data received")
			}
			break
		}

		result = append(result, buf[:n]...)

		// Check for frame end marker 0x16
		for i := len(result) - n; i < len(result); i++ {
			if result[i] == 0x16 {
				return result, nil
			}
		}
	}

	return result, nil
}

// IsOpen returns whether the serial port is open
func (s *SerialTransport) IsOpen() bool {
	return s.open
}

// parityStringToSerial converts parity string to serial.Parity
func parityStringToSerial(parity string) serial.Parity {
	switch parity {
	case "O":
		return serial.OddParity
	case "E":
		return serial.EvenParity
	case "M":
		return serial.MarkParity
	case "S":
		return serial.SpaceParity
	default:
		return serial.NoParity
	}
}

// stopBitsIntToSerial converts stop bits int to serial.StopBits
func stopBitsIntToSerial(stopBits int) serial.StopBits {
	switch stopBits {
	case 15:
		return serial.OnePointFiveStopBits
	case 2:
		return serial.TwoStopBits
	default:
		return serial.OneStopBit
	}
}
