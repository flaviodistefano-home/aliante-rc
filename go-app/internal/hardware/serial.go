package hardware

import (
	"io"
	"runtime"
	"sort"
	"strings"
	"time"

	"go.bug.st/serial"
)

const arduinoBootloaderSettle = 1700 * time.Millisecond

// SerialPortOpener implementa protocol.PortOpener usando go.bug.st/serial.
type SerialPortOpener struct {
	BootloaderSettle time.Duration
}

// NewSerialPortOpener crea un adattatore seriale USB reale.
func NewSerialPortOpener() *SerialPortOpener {
	return &SerialPortOpener{
		BootloaderSettle: arduinoBootloaderSettle,
	}
}

// ListPorts restituisce le porte seriali candidate filtrando le porte virtuali non USB su macOS.
func (o *SerialPortOpener) ListPorts() ([]string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, err
	}
	return FilterSerialPorts(ports, runtime.GOOS), nil
}

// Open apre la porta seriale al baud rate specificato e attende l'eventuale reset DTR di Arduino Nano.
func (o *SerialPortOpener) Open(portName string, baud int) (io.ReadWriteCloser, error) {
	mode := &serial.Mode{
		BaudRate: baud,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}
	p, err := serial.Open(portName, mode)
	if err != nil {
		return nil, err
	}
	_ = p.SetReadTimeout(250 * time.Millisecond)
	if o.BootloaderSettle > 0 {
		time.Sleep(o.BootloaderSettle)
	}
	_ = p.ResetInputBuffer()
	return p, nil
}

// FilterSerialPorts seleziona su macOS le porte /dev/cu.* USB escludendo Bluetooth/console di sistema.
func FilterSerialPorts(ports []string, goos string) []string {
	if goos != "darwin" {
		out := append([]string(nil), ports...)
		sort.Strings(out)
		return out
	}

	var preferred []string
	for _, p := range ports {
		if !strings.HasPrefix(p, "/dev/cu.") {
			continue
		}
		lower := strings.ToLower(p)
		if strings.Contains(lower, "bluetooth") ||
			strings.Contains(lower, "debug-console") ||
			strings.Contains(lower, "wlan") {
			continue
		}
		preferred = append(preferred, p)
	}

	// Priorità ai nomi tipici di Arduino Nano / adattatori USB-Serial (usbserial, usbmodem, wchusbserial)
	sort.SliceStable(preferred, func(i, j int) bool {
		pi := isLikelyArduinoPort(preferred[i])
		pj := isLikelyArduinoPort(preferred[j])
		if pi != pj {
			return pi
		}
		return preferred[i] < preferred[j]
	})
	return preferred
}

func isLikelyArduinoPort(port string) bool {
	lower := strings.ToLower(port)
	return strings.Contains(lower, "usbserial") ||
		strings.Contains(lower, "usbmodem") ||
		strings.Contains(lower, "wchusbserial")
}
