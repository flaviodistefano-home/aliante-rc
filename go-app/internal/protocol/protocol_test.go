package protocol

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// mockReadWriter simula una porta seriale in memoria senza hardware reale.
type mockReadWriter struct {
	mu       sync.Mutex
	written  bytes.Buffer
	response []byte
	delay    time.Duration
	closed   bool
}

func (m *mockReadWriter) Write(p []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return 0, errors.New("porta chiusa")
	}
	return m.written.Write(p)
}

func (m *mockReadWriter) Read(p []byte) (int, error) {
	if m.delay > 0 {
		time.Sleep(m.delay)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return 0, io.EOF
	}
	if len(m.response) == 0 {
		return 0, io.EOF
	}
	n := copy(p, m.response)
	m.response = m.response[n:]
	return n, nil
}

func (m *mockReadWriter) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil
}

func (m *mockReadWriter) WrittenString() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.written.String()
}

// mockPortOpener simula l'enumerazione e l'apertura delle porte seriali su macOS.
type mockPortOpener struct {
	ports   []string
	devices map[string]*mockReadWriter
}

func (o *mockPortOpener) ListPorts() ([]string, error) {
	out := make([]string, len(o.ports))
	copy(out, o.ports)
	return out, nil
}

func (o *mockPortOpener) Open(port string, baud int) (io.ReadWriteCloser, error) {
	if baud != DefaultBaudRate {
		return nil, errors.New("baud rate inatteso")
	}
	dev, ok := o.devices[port]
	if !ok {
		return nil, errors.New("porta non trovata")
	}
	// Reset closed flag for repeated connection attempts in test
	dev.mu.Lock()
	dev.closed = false
	dev.mu.Unlock()
	return dev, nil
}

func Test_TEST01_HandshakeValidoENonValido(t *testing.T) {
	t.Run("risposta valida GLIDER_CTRL", func(t *testing.T) {
		rw := &mockReadWriter{
			response: []byte("GLIDER_CTRL|NANO|FW_0.1\n"),
		}
		info, err := Handshake(rw, 500*time.Millisecond)
		if err != nil {
			t.Fatalf("handshake valido fallito: %v", err)
		}
		if rw.WrittenString() != "HELLO?\n" {
			t.Fatalf("inviato %q, atteso %q", rw.WrittenString(), "HELLO?\n")
		}
		if info.Board != "NANO" || info.Firmware != "FW_0.1" {
			t.Fatalf("info inattese: %+v", info)
		}
	})

	t.Run("risposta non compatibile", func(t *testing.T) {
		rw := &mockReadWriter{
			response: []byte("UNKNOWN_DEV\n"),
		}
		_, err := Handshake(rw, 500*time.Millisecond)
		if err == nil {
			t.Fatal("atteso errore per dispositivo non compatibile, ottenuto nil")
		}
	})

	t.Run("timeout oltre 500ms", func(t *testing.T) {
		rw := &mockReadWriter{
			response: []byte("GLIDER_CTRL|NANO|FW_0.1\n"),
			delay:    150 * time.Millisecond,
		}
		_, err := Handshake(rw, 40*time.Millisecond)
		if err == nil {
			t.Fatal("atteso errore di timeout, ottenuto nil")
		}
	})
}

func Test_TEST02_SerializzazioneComandi(t *testing.T) {
	cmd := ServoCommand{
		Timone:     90,
		Coda:       95,
		AlettoneSx: 45,
		AlettoneDx: 135,
	}
	gotCmd := FormatCommand(cmd)
	wantCmd := "CMD,90,95,45,135\n"
	if gotCmd != wantCmd {
		t.Fatalf("FormatCommand = %q, atteso %q", gotCmd, wantCmd)
	}

	gotFS := FormatSetFailsafe(1000)
	wantFS := "SET_FAILSAFE,1000\n"
	if gotFS != wantFS {
		t.Fatalf("FormatSetFailsafe = %q, atteso %q", gotFS, wantFS)
	}
}

func Test_TEST07_RiconnessioneAutomaticaCambioPorta(t *testing.T) {
	opener := &mockPortOpener{
		ports: []string{"/dev/cu.usbserial-10", "/dev/cu.usbserial-20"},
		devices: map[string]*mockReadWriter{
			"/dev/cu.usbserial-10": {
				// Simula porta salvata che non risponde entro il timeout handshake
				response: nil,
				delay:    150 * time.Millisecond,
			},
			"/dev/cu.usbserial-20": {
				response: []byte("GLIDER_CTRL|NANO|FW_0.1\n"),
			},
		},
	}

	mgr := NewSerialManager(opener)
	mgr.HandshakeTimeout = 50 * time.Millisecond

	info, err := mgr.ConnectOrReconnect("/dev/cu.usbserial-10")
	if err != nil {
		t.Fatalf("riconnessione fallita: %v", err)
	}
	if !mgr.IsConnected() {
		t.Fatal("atteso stato Connesso dopo riconnessione")
	}
	if info.Port != "/dev/cu.usbserial-20" {
		t.Fatalf("porta connessa = %q, atteso %q", info.Port, "/dev/cu.usbserial-20")
	}
	if !strings.Contains(opener.devices["/dev/cu.usbserial-20"].WrittenString(), "HELLO?\n") {
		t.Fatal("atteso invio HELLO? sulla nuova porta")
	}
}
