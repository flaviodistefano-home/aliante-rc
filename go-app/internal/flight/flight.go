package flight

import (
	"context"
	"math"
	"sync"
	"time"

	"aliante-rc/go-app/internal/config"
	"aliante-rc/go-app/internal/protocol"
)

const (
	DefaultLoopInterval  = 20 * time.Millisecond
	DefaultTestStepTicks = 25 // ~500 ms per passo a ciclo 20 ms
)

// TestSurface identifica quale superficie testare con la sequenza automatica.
type TestSurface int

const (
	TestCoda TestSurface = iota
	TestTimone
	TestAlettoni
)

// ControllerDevice descrive un joystick o gamepad rilevato dal sistema.
type ControllerDevice struct {
	ID        string
	Name      string
	AxisCount int
}

// ControllerSnapshot rappresenta lo stato istantaneo degli assi normalizzati [-1.0, +1.0].
type ControllerSnapshot struct {
	Connected bool
	DeviceID  string
	Axes      []float64
}

// JoystickProvider astrae la lettura hardware del joystick o gamepad PlayStation.
type JoystickProvider interface {
	ListDevices() ([]ControllerDevice, error)
	SelectDevice(id string) error
	ReadSnapshot() ControllerSnapshot
}

// CommandSink astrae il canale di invio dei comandi verso Arduino.
type CommandSink interface {
	IsConnected() bool
	SendCommand(cmd protocol.ServoCommand) error
}

// EngineStatus espone lo stato dei semafori, test e fail-safe per la Dashboard.
type EngineStatus struct {
	ArduinoConnected  bool
	JoystickConnected bool
	TestActive        bool
	ActiveTestSurface TestSurface
	SoftwareFailsafe  bool
	LastTelemetry     protocol.ServoCommand
}

type runningTest struct {
	surface    TestSurface
	stepIdx    int
	tickInStep int
}

// MapAxisToAngle converte un asse normalizzato [-1.0, +1.0] in gradi servo applicando deadzone, reverse e limite di corsa.
func MapAxisToAngle(raw float64, deadzonePercent float64, travelLimitDeg int, reverse bool) int {
	if math.IsNaN(raw) {
		return protocol.ServoNeutral
	}
	if raw > 1.0 {
		raw = 1.0
	} else if raw < -1.0 {
		raw = -1.0
	}

	dz := deadzonePercent / 100.0
	if dz < 0 {
		dz = 0
	} else if dz >= 0.99 {
		dz = 0.99
	}

	absRaw := math.Abs(raw)
	if absRaw <= dz {
		return protocol.ServoNeutral
	}

	sign := 1.0
	if raw < 0 {
		sign = -1.0
	}
	scaled := sign * (absRaw - dz) / (1.0 - dz)
	if reverse {
		scaled = -scaled
	}

	angle := protocol.ServoNeutral + int(math.Round(scaled*float64(travelLimitDeg)))
	return protocol.ClampAngle(angle)
}

// ComputeServoCommands calcola gli angoli dei 4 servi a partire dagli assi letti dal controller.
func ComputeServoCommands(axes []float64, joyCfg config.JoystickConfig, params config.FlightParams) protocol.ServoCommand {
	eval := func(b config.AxisBinding) int {
		if b.AxisIndex < 0 || b.AxisIndex >= len(axes) {
			return protocol.ServoNeutral
		}
		return MapAxisToAngle(axes[b.AxisIndex], params.DeadzonePercent, params.TravelLimitDeg, b.Reverse)
	}

	timone := eval(joyCfg.Timone)
	coda := eval(joyCfg.Coda)
	alSx := eval(joyCfg.Alettoni)
	alDx := alSx
	if params.AileronMode == config.AileronModeInverted {
		alDx = protocol.ClampAngle(2*protocol.ServoNeutral - alSx)
	}

	return protocol.ServoCommand{
		Timone:     timone,
		Coda:       coda,
		AlettoneSx: alSx,
		AlettoneDx: alDx,
	}
}

// Engine coordina lettura joystick, test automatici, priorità joystick, fail-safe software e telemetria.
type Engine struct {
	LoopInterval  time.Duration
	TestStepTicks int
	OnStatus      func(EngineStatus)

	mu                   sync.Mutex
	store                *config.Store
	joy                  JoystickProvider
	sink                 CommandSink
	wasJoystickConnected bool
	softwareFailsafe     bool
	activeTest           *runningTest
	lastStatus           EngineStatus
}

// NewEngine crea il motore di controllo principale della Ground Station.
func NewEngine(store *config.Store, joy JoystickProvider, sink CommandSink) *Engine {
	return &Engine{
		LoopInterval:  DefaultLoopInterval,
		TestStepTicks: DefaultTestStepTicks,
		store:         store,
		joy:           joy,
		sink:          sink,
		lastStatus: EngineStatus{
			LastTelemetry: protocol.NeutralCommand(),
		},
	}
}

// StartTest avvia una sequenza di test automatico su una superficie mobile (funziona anche senza joystick).
func (e *Engine) StartTest(surface TestSurface) {
	e.mu.Lock()
	e.softwareFailsafe = false
	e.activeTest = &runningTest{surface: surface}
	e.mu.Unlock()
}

// ResetCenter interrompe qualsiasi test o fail-safe software e riporta subito tutti i 4 servi a 90°.
func (e *Engine) ResetCenter() {
	e.mu.Lock()
	e.activeTest = nil
	e.softwareFailsafe = false
	neutral := protocol.NeutralCommand()
	e.sendAndUpdateLocked(neutral, e.lastStatus.JoystickConnected)
	e.mu.Unlock()
}

// IsTestActive indica se è in corso un test automatico dei servi.
func (e *Engine) IsTestActive() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.activeTest != nil
}

// Status restituisce una fotografia aggiornata dello stato per la Dashboard.
func (e *Engine) Status() EngineStatus {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lastStatus
}

// Run esegue il ciclo di controllo periodico (default ~20 ms) fino alla cancellazione del contesto.
func (e *Engine) Run(ctx context.Context) {
	interval := e.LoopInterval
	if interval <= 0 {
		interval = DefaultLoopInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.Tick()
		}
	}
}

// Tick esegue un singolo passo deterministico del ciclo di controllo.
func (e *Engine) Tick() {
	cfg := e.store.Get()

	var snap ControllerSnapshot
	if e.joy != nil {
		snap = e.joy.ReadSnapshot()
	}

	e.mu.Lock()
	if snap.Connected {
		e.wasJoystickConnected = true
		e.softwareFailsafe = false
		if e.activeTest != nil && joystickMovedBeyondDeadzone(snap.Axes, cfg.Joystick, cfg.FlightParams.DeadzonePercent) {
			// Priorità immediata al joystick se mosso oltre la deadzone.
			e.activeTest = nil
		}
	}

	var cmd protocol.ServoCommand
	switch {
	case e.activeTest != nil:
		cmd = e.advanceTestLocked(cfg.FlightParams)
	case !snap.Connected && (e.wasJoystickConnected || e.softwareFailsafe):
		e.softwareFailsafe = true
		cmd = protocol.FailsafeCommand()
	case snap.Connected:
		cmd = ComputeServoCommands(snap.Axes, cfg.Joystick, cfg.FlightParams)
	default:
		cmd = protocol.NeutralCommand()
	}

	e.sendAndUpdateLocked(cmd, snap.Connected)
	cb := e.OnStatus
	statusCopy := e.lastStatus
	e.mu.Unlock()

	if cb != nil {
		cb(statusCopy)
	}
}

func (e *Engine) advanceTestLocked(params config.FlightParams) protocol.ServoCommand {
	steps := buildTestSteps(e.activeTest.surface, params)
	cmd := steps[e.activeTest.stepIdx]

	stepTicks := e.TestStepTicks
	if stepTicks <= 0 {
		stepTicks = DefaultTestStepTicks
	}

	e.activeTest.tickInStep++
	if e.activeTest.tickInStep >= stepTicks {
		e.activeTest.tickInStep = 0
		e.activeTest.stepIdx++
		if e.activeTest.stepIdx >= len(steps) {
			e.activeTest = nil
		}
	}
	return cmd
}

func (e *Engine) sendAndUpdateLocked(cmd protocol.ServoCommand, joyConnected bool) {
	arduinoConnected := e.sink != nil && e.sink.IsConnected()
	if arduinoConnected {
		if err := e.sink.SendCommand(cmd); err != nil {
			arduinoConnected = e.sink.IsConnected()
		}
	}

	var activeSurface TestSurface
	if e.activeTest != nil {
		activeSurface = e.activeTest.surface
	}

	e.lastStatus = EngineStatus{
		ArduinoConnected:  arduinoConnected,
		JoystickConnected: joyConnected,
		TestActive:        e.activeTest != nil,
		ActiveTestSurface: activeSurface,
		SoftwareFailsafe:  e.softwareFailsafe,
		LastTelemetry:     cmd,
	}
}

func buildTestSteps(surface TestSurface, params config.FlightParams) []protocol.ServoCommand {
	minAngle := protocol.ClampAngle(protocol.ServoNeutral - params.TravelLimitDeg)
	maxAngle := protocol.ClampAngle(protocol.ServoNeutral + params.TravelLimitDeg)
	neutral := protocol.NeutralCommand()

	switch surface {
	case TestCoda:
		return []protocol.ServoCommand{
			neutral,
			{Timone: 90, Coda: minAngle, AlettoneSx: 90, AlettoneDx: 90},
			{Timone: 90, Coda: maxAngle, AlettoneSx: 90, AlettoneDx: 90},
			neutral,
		}
	case TestTimone:
		return []protocol.ServoCommand{
			neutral,
			{Timone: minAngle, Coda: 90, AlettoneSx: 90, AlettoneDx: 90},
			{Timone: maxAngle, Coda: 90, AlettoneSx: 90, AlettoneDx: 90},
			neutral,
		}
	case TestAlettoni:
		if params.AileronMode == config.AileronModeInverted {
			return []protocol.ServoCommand{
				neutral,
				{Timone: 90, Coda: 90, AlettoneSx: minAngle, AlettoneDx: maxAngle},
				{Timone: 90, Coda: 90, AlettoneSx: maxAngle, AlettoneDx: minAngle},
				neutral,
			}
		}
		return []protocol.ServoCommand{
			neutral,
			{Timone: 90, Coda: 90, AlettoneSx: minAngle, AlettoneDx: minAngle},
			{Timone: 90, Coda: 90, AlettoneSx: maxAngle, AlettoneDx: maxAngle},
			neutral,
		}
	default:
		return []protocol.ServoCommand{neutral}
	}
}

func joystickMovedBeyondDeadzone(axes []float64, joyCfg config.JoystickConfig, deadzonePercent float64) bool {
	dz := deadzonePercent / 100.0
	if dz < 0 {
		dz = 0
	}
	bindings := []config.AxisBinding{joyCfg.Timone, joyCfg.Coda, joyCfg.Alettoni}
	for _, b := range bindings {
		if b.AxisIndex >= 0 && b.AxisIndex < len(axes) {
			if math.Abs(axes[b.AxisIndex]) > dz {
				return true
			}
		}
	}
	return false
}
