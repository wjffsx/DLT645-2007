package transport

import (
	"testing"

	"github.com/wjffsx/DLT645-2007"
	"go.bug.st/serial"
)

func TestParityStringToSerial(t *testing.T) {
	tests := []struct {
		input    string
		expected serial.Parity
	}{
		{"N", serial.NoParity},
		{"O", serial.OddParity},
		{"E", serial.EvenParity},
		{"M", serial.MarkParity},
		{"S", serial.SpaceParity},
		{"", serial.NoParity},
		{"X", serial.NoParity},
	}

	for _, tt := range tests {
		result := parityStringToSerial(tt.input)
		if result != tt.expected {
			t.Errorf("parityStringToSerial(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestStopBitsIntToSerial(t *testing.T) {
	tests := []struct {
		input    int
		expected serial.StopBits
	}{
		{1, serial.OneStopBit},
		{15, serial.OnePointFiveStopBits},
		{2, serial.TwoStopBits},
		{0, serial.OneStopBit},
		{3, serial.OneStopBit},
	}

	for _, tt := range tests {
		result := stopBitsIntToSerial(tt.input)
		if result != tt.expected {
			t.Errorf("stopBitsIntToSerial(%d) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestNewSerial(t *testing.T) {
	cfg := DefaultSerialConfig()
	st, err := NewSerial(cfg)
	if err != nil {
		t.Errorf("unexpected error from NewSerial: %v", err)
	}
	if st.IsOpen() {
		t.Error("expected serial transport to be closed initially")
	}
}

func TestSerialTransportImplementsInterface(t *testing.T) {
	var _ dlt645.Transport = (*SerialTransport)(nil)
}

func TestSerialTransportCloseNotOpen(t *testing.T) {
	cfg := DefaultSerialConfig()
	st, _ := NewSerial(cfg)

	err := st.Close()
	if err != nil {
		t.Errorf("unexpected error on Close when not open: %v", err)
	}
}

func TestSerialTransportSendNotOpen(t *testing.T) {
	cfg := DefaultSerialConfig()
	st, _ := NewSerial(cfg)

	err := st.Send([]byte{0x01})
	if err == nil {
		t.Error("expected error when sending on closed transport")
	}
}

func TestSerialTransportReceiveNotOpen(t *testing.T) {
	cfg := DefaultSerialConfig()
	st, _ := NewSerial(cfg)

	_, err := st.Receive(0)
	if err == nil {
		t.Error("expected error when receiving on closed transport")
	}
}
