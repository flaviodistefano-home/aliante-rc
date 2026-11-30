package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
)

const (
	// AxisUnassigned indica che una superficie non è associata ad alcun asse (neutro fisso a 90°).
	AxisUnassigned = -1

	MinTravelLimitDeg    = 10
	MaxTravelLimitDeg    = 90
	MinDeadzonePercent   = 0.0
	MaxDeadzonePercent   = 15.0
	MinFailsafeTimeoutMs = 300
	MaxFailsafeTimeoutMs = 5000
)

// AileronMode definisce la relazione tra alettone sinistro e alettone destro.
type AileronMode string

const (
	AileronModeInverted AileronMode = "inverted"
	AileronModeUguali   AileronMode = "uguali"
)

// ArduinoConfig contiene i dati di connessione e l'alias della scheda.
type ArduinoConfig struct {
	Port           string `json:"port"`
	Alias          string `json:"alias"`
	ConnectionType string `json:"connection_type"`
}

// AxisBinding associa una superficie mobile a un asse fisico del controller.
type AxisBinding struct {
	AxisIndex int  `json:"axis_index"`
	Reverse   bool `json:"reverse"`
}

// JoystickConfig contiene il dispositivo scelto, l'alias e la calibrazione dei 3 comandi.
type JoystickConfig struct {
	DeviceID string      `json:"device_id"`
	Alias    string      `json:"alias"`
	Timone   AxisBinding `json:"timone"`
	Coda     AxisBinding `json:"coda"`
	Alettoni AxisBinding `json:"alettoni"`
}

// FlightParams contiene i parametri configurabili nella schermata Parametri di Volo.
type FlightParams struct {
	TravelLimitDeg    int         `json:"travel_limit_deg"`
	DeadzonePercent   float64     `json:"deadzone_percent"`
	AileronMode       AileronMode `json:"aileron_mode"`
	FailsafeTimeoutMs int         `json:"failsafe_timeout_ms"`
}

// AppConfig è la configurazione completa salvata in config.json.
type AppConfig struct {
	Arduino      ArduinoConfig  `json:"arduino"`
	Joystick     JoystickConfig `json:"joystick"`
	FlightParams FlightParams   `json:"flight_params"`
}

// DefaultFlightParams restituisce i valori predefiniti per i parametri di volo.
func DefaultFlightParams() FlightParams {
	return FlightParams{
		TravelLimitDeg:    45,
		DeadzonePercent:   2.0,
		AileronMode:       AileronModeInverted,
		FailsafeTimeoutMs: 1000,
	}
}

// DefaultConfig restituisce la configurazione iniziale sicura dell'applicazione.
func DefaultConfig() AppConfig {
	return AppConfig{
		Arduino: ArduinoConfig{
			ConnectionType: "USB",
		},
		Joystick: JoystickConfig{
			Timone:   AxisBinding{AxisIndex: AxisUnassigned},
			Coda:     AxisBinding{AxisIndex: AxisUnassigned},
			Alettoni: AxisBinding{AxisIndex: AxisUnassigned},
		},
		FlightParams: DefaultFlightParams(),
	}
}

// Validate verifica che tutti i parametri della configurazione siano validi e dentro i limiti sicuri.
func Validate(cfg AppConfig) error {
	if cfg.Arduino.ConnectionType != "" && cfg.Arduino.ConnectionType != "USB" {
		return fmt.Errorf("tipo collegamento non supportato in v0.1: %q", cfg.Arduino.ConnectionType)
	}
	if cfg.Joystick.Timone.AxisIndex < AxisUnassigned ||
		cfg.Joystick.Coda.AxisIndex < AxisUnassigned ||
		cfg.Joystick.Alettoni.AxisIndex < AxisUnassigned {
		return errors.New("indice asse joystick non valido (< -1)")
	}

	fp := cfg.FlightParams
	if fp.TravelLimitDeg < MinTravelLimitDeg || fp.TravelLimitDeg > MaxTravelLimitDeg {
		return fmt.Errorf("limite corsa fuori range [%d..%d]: %d", MinTravelLimitDeg, MaxTravelLimitDeg, fp.TravelLimitDeg)
	}
	if math.IsNaN(fp.DeadzonePercent) || math.IsInf(fp.DeadzonePercent, 0) ||
		fp.DeadzonePercent < MinDeadzonePercent || fp.DeadzonePercent > MaxDeadzonePercent {
		return fmt.Errorf("deadzone fuori range [%.1f..%.1f]: %v", MinDeadzonePercent, MaxDeadzonePercent, fp.DeadzonePercent)
	}
	if fp.AileronMode != AileronModeInverted && fp.AileronMode != AileronModeUguali {
		return fmt.Errorf("modalità alettoni non valida: %q", fp.AileronMode)
	}
	if fp.FailsafeTimeoutMs < MinFailsafeTimeoutMs || fp.FailsafeTimeoutMs > MaxFailsafeTimeoutMs {
		return fmt.Errorf("timeout fail-safe fuori range [%d..%d]: %d", MinFailsafeTimeoutMs, MaxFailsafeTimeoutMs, fp.FailsafeTimeoutMs)
	}
	return nil
}

// Store gestisce in sicurezza lettura, aggiornamento, salvataggio ed export/import della configurazione.
type Store struct {
	mu  sync.RWMutex
	cfg AppConfig
}

// NewStore inizializza uno Store con la configurazione indicata.
func NewStore(initial AppConfig) *Store {
	return &Store{cfg: initial}
}

// Get restituisce una copia della configurazione attiva.
func (s *Store) Get() AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// Set valida e applica una nuova configurazione in memoria.
func (s *Store) Set(cfg AppConfig) error {
	if cfg.Arduino.ConnectionType == "" {
		cfg.Arduino.ConnectionType = "USB"
	}
	if err := Validate(cfg); err != nil {
		return err
	}
	s.mu.Lock()
	s.cfg = cfg
	s.mu.Unlock()
	return nil
}

// Load carica e valida un file config.json, conservando la configurazione precedente in caso di errore.
func (s *Store) Load(path string) error {
	return s.Import(path)
}

// Save scrive su disco la configurazione corrente.
func (s *Store) Save(path string) error {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o600)
}

// Export valida la configurazione corrente e la esporta nel file specificato.
func (s *Store) Export(path string) error {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	if err := Validate(cfg); err != nil {
		return err
	}
	return s.Save(path)
}

// Import legge e valida un file JSON prima di sostituire la configurazione attiva (rollback automatico in caso di errore).
func (s *Store) Import(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var candidate AppConfig
	if err := json.Unmarshal(data, &candidate); err != nil {
		return fmt.Errorf("file configurazione non valido: %w", err)
	}
	if candidate.Arduino.ConnectionType == "" {
		candidate.Arduino.ConnectionType = "USB"
	}
	if err := Validate(candidate); err != nil {
		return fmt.Errorf("parametri configurazione non validi: %w", err)
	}

	s.mu.Lock()
	s.cfg = candidate
	s.mu.Unlock()
	return nil
}
