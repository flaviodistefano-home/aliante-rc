package hardware

import (
	"reflect"
	"testing"
)

func TestFilterSerialPortsDarwin(t *testing.T) {
	raw := []string{
		"/dev/tty.usbserial-1410",
		"/dev/cu.Bluetooth-Incoming-Port",
		"/dev/cu.debug-console",
		"/dev/cu.usbserial-1410",
		"/dev/cu.usbmodem101",
		"/dev/cu.otherdevice",
	}

	got := FilterSerialPorts(raw, "darwin")
	want := []string{
		"/dev/cu.usbmodem101",
		"/dev/cu.usbserial-1410",
		"/dev/cu.otherdevice",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterSerialPorts = %v, atteso %v", got, want)
	}
}
