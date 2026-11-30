package protocol

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaudRate         = 115200
	DefaultHandshakeTimeout = 500 * time.Millisecond

	HandshakeQuery  = "HELLO?\n"
	HandshakePrefix = "GLIDER_CTRL|"

	ServoMin         = 0
	ServoNeutral     = 90
	ServoMax         = 180
	FailsafeElevator = 95
)

// ServoCommand rappresenta i 4 angoli target (in gradi 0-180) inviati ai servocomandi.
type ServoCommand struct {
	Timone     int
	Coda       int
	AlettoneSx int
	AlettoneDx int
}

// NeutralCommand restituisce tutti i 4 servocomandi al centro neutro (90°).
func NeutralCommand() ServoCommand {
	return ServoCommand{
		Timone:     ServoNeutral,
		Coda:       ServoNeutral,
		AlettoneSx: ServoNeutral,
		AlettoneDx: ServoNeutral,
	}
}

// FailsafeCommand restituisce la posizione di planata sicura (Coda 95°, altri 90°).
func FailsafeCommand() ServoCommand {
	return ServoCommand{
		Timone:     ServoNeutral,
		Coda:       FailsafeElevator,
		AlettoneSx: ServoNeutral,
		AlettoneDx: ServoNeutral,
	}
}

// DeviceInfo contiene i metadati ricevuti dall'handshake seriale con Arduino.
type DeviceInfo struct {
	Board    string
	Firmware string
	Port     string
}

// PortOpener astrae l'enumerazione e l'apertura delle porte seriali per testabilità senza hardware.
type PortOpener interface {
	ListPorts() ([]string, error)
	Open(port string, baud int) (io.ReadWriteCloser, error)
}

// ClampAngle limita un angolo nell'intervallo sicuro [0, 180] gradi.
func ClampAngle(deg int) int {
	if deg < ServoMin {
		return ServoMin
	}
	if deg > ServoMax {
		return ServoMax
	}
	return deg
}

// FormatCommand serializza i 4 angoli nel formato CMD,<t>,<c>,<asx>,<adx>\n.
func FormatCommand(cmd ServoCommand) string {
	return fmt.Sprintf(
		"CMD,%d,%d,%d,%d\n",
		ClampAngle(cmd.Timone),
		ClampAngle(cmd.Coda),
		ClampAngle(cmd.AlettoneSx),
		ClampAngle(cmd.AlettoneDx),
	)
}

// FormatSetFailsafe serializza il comando di configurazione timeout fail-safe.
func FormatSetFailsafe(timeoutMs int) string {
	return fmt.Sprintf("SET_FAILSAFE,%d\n", timeoutMs)
}

// ParseHandshakeResponse valida e decodifica la risposta GLIDER_CTRL|<board>|<fw>.
func ParseHandshakeResponse(line string) (DeviceInfo, error) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, HandshakePrefix) {
		return DeviceInfo{}, fmt.Errorf("risposta handshake non valida: %q", trimmed)
	}
	parts := strings.Split(trimmed, "|")
	if len(parts) < 3 || parts[1] == "" || parts[2] == "" {
		return DeviceInfo{}, fmt.Errorf("formato handshake incompleto: %q", trimmed)
	}
	return DeviceInfo{
		Board:    parts[1],
		Firmware: parts[2],
	}, nil
}

// Handshake invia HELLO? e attende una risposta GLIDER_CTRL|... entro timeout.
func Handshake(rw io.ReadWriter, timeout time.Duration) (DeviceInfo, error) {
	if rw == nil {
		return DeviceInfo{}, errors.New("canale seriale nil")
	}
	if timeout <= 0 {
		timeout = DefaultHandshakeTimeout
	}

	if _, err := io.WriteString(rw, HandshakeQuery); err != nil {
		return DeviceInfo{}, fmt.Errorf("invio HELLO? fallito: %w", err)
	}

	type readResult struct {
		line string
		err  error
	}
	ch := make(chan readResult, 1)
	go func() {
		reader := bufio.NewReader(rw)
		line, err := reader.ReadString('\n')
		ch <- readResult{line: line, err: err}
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case res := <-ch:
		if res.err != nil && res.line == "" {
			return DeviceInfo{}, fmt.Errorf("lettura risposta handshake fallita: %w", res.err)
		}
		return ParseHandshakeResponse(res.line)
	case <-timer.C:
		return DeviceInfo{}, fmt.Errorf("timeout handshake oltre %s", timeout)
	}
}

// SerialManager gestisce connessione, handshake, riconnessione automatica e invio comandi.
type SerialManager struct {
	HandshakeTimeout time.Duration

	mu        sync.Mutex
	opener    PortOpener
	conn      io.ReadWriteCloser
	info      DeviceInfo
	connected bool
}

// NewSerialManager crea un gestore seriale basato sul PortOpener fornito.
func NewSerialManager(opener PortOpener) *SerialManager {
	return &SerialManager{
		HandshakeTimeout: DefaultHandshakeTimeout,
		opener:           opener,
	}
}

// DetectAll scansiona tutte le porte disponibili restituendo i dispositivi compatibili rilevati.
func (m *SerialManager) DetectAll() ([]DeviceInfo, error) {
	if m.opener == nil {
		return nil, errors.New("PortOpener non configurato")
	}
	ports, err := m.opener.ListPorts()
	if err != nil {
		return nil, err
	}

	var found []DeviceInfo
	for _, port := range ports {
		info, conn, err := m.probePort(port)
		if err != nil {
			continue
		}
		_ = conn.Close()
		found = append(found, info)
	}
	return found, nil
}

// Connect tenta l'handshake sulla porta specificata e attiva la connessione se valida.
func (m *SerialManager) Connect(port string) (DeviceInfo, error) {
	if m.opener == nil {
		return DeviceInfo{}, errors.New("PortOpener non configurato")
	}
	info, conn, err := m.probePort(port)
	if err != nil {
		return DeviceInfo{}, err
	}

	m.mu.Lock()
	if m.conn != nil {
		_ = m.conn.Close()
	}
	m.conn = conn
	m.info = info
	m.connected = true
	m.mu.Unlock()

	return info, nil
}

// ConnectOrReconnect prova prima la porta salvata e, in caso di mancata risposta, scansiona tutte le altre porte USB.
func (m *SerialManager) ConnectOrReconnect(savedPort string) (DeviceInfo, error) {
	if savedPort != "" {
		if info, err := m.Connect(savedPort); err == nil {
			return info, nil
		}
	}

	if m.opener == nil {
		return DeviceInfo{}, errors.New("PortOpener non configurato")
	}
	ports, err := m.opener.ListPorts()
	if err != nil {
		return DeviceInfo{}, err
	}

	for _, port := range ports {
		if port == savedPort {
			continue
		}
		if info, err := m.Connect(port); err == nil {
			return info, nil
		}
	}
	return DeviceInfo{}, errors.New("nessun Arduino compatibile rilevato sulle porte disponibili")
}

// Disconnect chiude la connessione seriale attiva.
func (m *SerialManager) Disconnect() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connected = false
	m.info = DeviceInfo{}
	if m.conn == nil {
		return nil
	}
	err := m.conn.Close()
	m.conn = nil
	return err
}

// IsConnected indica se è presente una connessione seriale attiva e validata.
func (m *SerialManager) IsConnected() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.connected && m.conn != nil
}

// CurrentInfo restituisce i dettagli della scheda attualmente connessa.
func (m *SerialManager) CurrentInfo() DeviceInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.info
}

// SendCommand invia i 4 angoli ai servocomandi su porta seriale.
func (m *SerialManager) SendCommand(cmd ServoCommand) error {
	return m.writeLine(FormatCommand(cmd))
}

// SendSetFailsafe invia ad Arduino il timeout configurato per il fail-safe.
func (m *SerialManager) SendSetFailsafe(timeoutMs int) error {
	return m.writeLine(FormatSetFailsafe(timeoutMs))
}

func (m *SerialManager) writeLine(line string) error {
	m.mu.Lock()
	conn := m.conn
	connected := m.connected
	m.mu.Unlock()

	if !connected || conn == nil {
		return errors.New("Arduino non connesso")
	}
	if _, err := io.WriteString(conn, line); err != nil {
		_ = m.Disconnect()
		return err
	}
	return nil
}

func (m *SerialManager) probePort(port string) (DeviceInfo, io.ReadWriteCloser, error) {
	conn, err := m.opener.Open(port, DefaultBaudRate)
	if err != nil {
		return DeviceInfo{}, nil, err
	}
	info, err := Handshake(conn, m.HandshakeTimeout)
	if err != nil {
		_ = conn.Close()
		return DeviceInfo{}, nil, err
	}
	info.Port = port
	return info, conn, nil
}
