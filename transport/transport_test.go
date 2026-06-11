package transport

import (
	"errors"
	"testing"
	"time"

	"github.com/wjffsx/DLT645-2007"
)

func TestDefaultSerialConfig(t *testing.T) {
	cfg := DefaultSerialConfig()

	if cfg.PortName != "COM1" {
		t.Errorf("expected PortName COM1, got %s", cfg.PortName)
	}
	if cfg.BaudRate != 2400 {
		t.Errorf("expected BaudRate 2400, got %d", cfg.BaudRate)
	}
	if cfg.DataBits != 8 {
		t.Errorf("expected DataBits 8, got %d", cfg.DataBits)
	}
	if cfg.Parity != "E" {
		t.Errorf("expected Parity E, got %s", cfg.Parity)
	}
	if cfg.StopBits != 1 {
		t.Errorf("expected StopBits 1, got %d", cfg.StopBits)
	}
	if cfg.Timeout != 3*time.Second {
		t.Errorf("expected Timeout 3s, got %v", cfg.Timeout)
	}
}

func TestWithPortName(t *testing.T) {
	cfg := DefaultSerialConfig()
	cfg.ApplyOptions(WithPortName("COM3"))

	if cfg.PortName != "COM3" {
		t.Errorf("expected PortName COM3, got %s", cfg.PortName)
	}
}

func TestWithBaudRate(t *testing.T) {
	cfg := DefaultSerialConfig()
	cfg.ApplyOptions(WithBaudRate(9600))

	if cfg.BaudRate != 9600 {
		t.Errorf("expected BaudRate 9600, got %d", cfg.BaudRate)
	}
}

func TestWithTimeout(t *testing.T) {
	cfg := DefaultSerialConfig()
	cfg.ApplyOptions(WithTimeout(5 * time.Second))

	if cfg.Timeout != 5*time.Second {
		t.Errorf("expected Timeout 5s, got %v", cfg.Timeout)
	}
}

func TestApplyOptionsMultiple(t *testing.T) {
	cfg := DefaultSerialConfig()
	cfg.ApplyOptions(
		WithPortName("/dev/ttyUSB0"),
		WithBaudRate(9600),
		WithTimeout(10*time.Second),
	)

	if cfg.PortName != "/dev/ttyUSB0" {
		t.Errorf("expected PortName /dev/ttyUSB0, got %s", cfg.PortName)
	}
	if cfg.BaudRate != 9600 {
		t.Errorf("expected BaudRate 9600, got %d", cfg.BaudRate)
	}
	if cfg.Timeout != 10*time.Second {
		t.Errorf("expected Timeout 10s, got %v", cfg.Timeout)
	}
	// Unchanged fields should keep defaults
	if cfg.DataBits != 8 {
		t.Errorf("expected DataBits 8, got %d", cfg.DataBits)
	}
	if cfg.Parity != "E" {
		t.Errorf("expected Parity E, got %s", cfg.Parity)
	}
}

func TestMockTransportOpenClose(t *testing.T) {
	m := NewMockTransport()

	if m.IsOpen() {
		t.Error("expected mock to be closed initially")
	}

	err := m.Open()
	if err != nil {
		t.Errorf("unexpected error on Open: %v", err)
	}
	if !m.IsOpen() {
		t.Error("expected mock to be open after Open()")
	}

	err = m.Close()
	if err != nil {
		t.Errorf("unexpected error on Close: %v", err)
	}
	if m.IsOpen() {
		t.Error("expected mock to be closed after Close()")
	}
}

func TestMockTransportOpenError(t *testing.T) {
	m := NewMockTransport()
	m.OpenErr = errors.New("open failed")

	err := m.Open()
	if err == nil {
		t.Error("expected error on Open")
	}
	if m.IsOpen() {
		t.Error("expected mock to remain closed on Open error")
	}
}

func TestMockTransportSendReceive(t *testing.T) {
	m := NewMockTransport()
	_ = m.Open()

	frame := []byte{0x68, 0x01, 0x02, 0x16}
	err := m.Send(frame)
	if err != nil {
		t.Errorf("unexpected error on Send: %v", err)
	}

	if len(m.SentData) != len(frame) {
		t.Errorf("expected sent data length %d, got %d", len(frame), len(m.SentData))
	}
	for i, b := range m.SentData {
		if b != frame[i] {
			t.Errorf("expected byte %d to be 0x%02X, got 0x%02X", i, frame[i], b)
		}
	}

	response := []byte{0x68, 0x03, 0x04, 0x16}
	m.SetResponse(response)

	recv, err := m.Receive(3 * time.Second)
	if err != nil {
		t.Errorf("unexpected error on Receive: %v", err)
	}
	if len(recv) != len(response) {
		t.Errorf("expected response length %d, got %d", len(response), len(recv))
	}
	for i, b := range recv {
		if b != response[i] {
			t.Errorf("expected byte %d to be 0x%02X, got 0x%02X", i, response[i], b)
		}
	}
}

func TestMockTransportSendError(t *testing.T) {
	m := NewMockTransport()
	m.SendErr = errors.New("send failed")

	err := m.Send([]byte{0x01})
	if err == nil {
		t.Error("expected error on Send")
	}
}

func TestMockTransportReceiveError(t *testing.T) {
	m := NewMockTransport()
	m.RecvErr = errors.New("receive failed")

	_, err := m.Receive(3 * time.Second)
	if err == nil {
		t.Error("expected error on Receive")
	}
}

func TestMockTransportReceiveNil(t *testing.T) {
	m := NewMockTransport()

	recv, err := m.Receive(3 * time.Second)
	if err != nil {
		t.Errorf("unexpected error on Receive: %v", err)
	}
	if recv != nil {
		t.Errorf("expected nil response, got %v", recv)
	}
}

func TestMockTransportImplementsInterface(t *testing.T) {
	var _ dlt645.Transport = (*MockTransport)(nil)
}
