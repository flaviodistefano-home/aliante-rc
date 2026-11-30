package flight

import (
	"sync"
	"testing"

	"aliante-rc/go-app/internal/config"
	"aliante-rc/go-app/internal/protocol"
)

type mockJoystick struct {
	mu       sync.Mutex
	devices  []ControllerDevice
	snapshot ControllerSnapshot
}

func (j *mockJoystick) ListDevices() ([]ControllerDevice, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]ControllerDevice(nil), j.devices...), nil
}

func (j *mockJoystick) SelectDevice(id string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.snapshot.DeviceID = id
	return nil
}

func (j *mockJoystick) ReadSnapshot() ControllerSnapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	axesCopy := make([]float64, len(j.snapshot.Axes))
	copy(axesCopy, j.snapshot.Axes)
	snap := j.snapshot
	snap.Axes = axesCopy
	return snap
}

func (j *mockJoystick) SetState(connected bool, axes ...float64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.snapshot.Connected = connected
	j.snapshot.Axes = append([]float64(nil), axes...)
}

type mockSink struct {
	mu        sync.Mutex
	connected bool
	commands  []protocol.ServoCommand
}

func (s *mockSink) IsConnected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connected
}

func (s *mockSink) SendCommand(cmd protocol.ServoCommand) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commands = append(s.commands, cmd)
	return nil
}

func (s *mockSink) LastCommand() (protocol.ServoCommand, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.commands) == 0 {
		return protocol.ServoCommand{}, false
	}
	return s.commands[len(s.commands)-1], true
}

func Test_TEST08_CalcoloGradiDeadzoneCorsaReverse(t *testing.T) {
	cases := []struct {
		name    string
		raw     float64
		reverse bool
		want    int
	}{
		{name: "dentro deadzone 2%", raw: 0.01, reverse: false, want: 90},
		{name: "centro esatto", raw: 0.0, reverse: false, want: 90},
		{name: "massimo positivo", raw: 1.0, reverse: false, want: 135},
		{name: "massimo negativo", raw: -1.0, reverse: false, want: 45},
		{name: "massimo positivo con reverse", raw: 1.0, reverse: true, want: 45},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := MapAxisToAngle(tc.raw, 2.0, 45, tc.reverse)
			if got != tc.want {
				t.Fatalf("MapAxisToAngle(%v, reverse=%v) = %d, atteso %d", tc.raw, tc.reverse, got, tc.want)
			}
		})
	}
}

func Test_TEST09_ModalitaAlettoniInvertedVsUguali(t *testing.T) {
	joyCfg := config.JoystickConfig{
		Timone:   config.AxisBinding{AxisIndex: config.AxisUnassigned},
		Coda:     config.AxisBinding{AxisIndex: config.AxisUnassigned},
		Alettoni: config.AxisBinding{AxisIndex: 0, Reverse: false},
	}
	// Con deadzone 0% e corsa 45°, +30° equivale a +30/45 = +0.6667 sull'asse X.
	axes := []float64{30.0 / 45.0}

	paramsInv := config.DefaultFlightParams()
	paramsInv.DeadzonePercent = 0
	paramsInv.TravelLimitDeg = 45
	paramsInv.AileronMode = config.AileronModeInverted

	cmdInv := ComputeServoCommands(axes, joyCfg, paramsInv)
	if cmdInv.AlettoneSx != 120 || cmdInv.AlettoneDx != 60 {
		t.Fatalf("Inverted atteso (120, 60), ottenuto (%d, %d)", cmdInv.AlettoneSx, cmdInv.AlettoneDx)
	}

	paramsSame := paramsInv
	paramsSame.AileronMode = config.AileronModeUguali

	cmdSame := ComputeServoCommands(axes, joyCfg, paramsSame)
	if cmdSame.AlettoneSx != 120 || cmdSame.AlettoneDx != 120 {
		t.Fatalf("Uguali atteso (120, 120), ottenuto (%d, %d)", cmdSame.AlettoneSx, cmdSame.AlettoneDx)
	}
}

func Test_TEST10_ControllerSenzaAsseZ(t *testing.T) {
	joyCfg := config.JoystickConfig{
		Timone:   config.AxisBinding{AxisIndex: config.AxisUnassigned},
		Coda:     config.AxisBinding{AxisIndex: 1},
		Alettoni: config.AxisBinding{AxisIndex: 0},
	}
	params := config.DefaultFlightParams()
	params.DeadzonePercent = 2.0
	params.TravelLimitDeg = 45
	params.AileronMode = config.AileronModeInverted

	// Gamepad a 2 assi (nessun asse Z disponibile)
	axes := []float64{1.0, -1.0}
	cmd := ComputeServoCommands(axes, joyCfg, params)

	if cmd.Timone != 90 {
		t.Fatalf("Timone con asse non assegnato = %d, atteso 90", cmd.Timone)
	}
	if cmd.Coda != 45 {
		t.Fatalf("Coda attesa = 45, ottenuta %d", cmd.Coda)
	}
	if cmd.AlettoneSx != 135 || cmd.AlettoneDx != 45 {
		t.Fatalf("Alettoni attesi (135, 45), ottenuti (%d, %d)", cmd.AlettoneSx, cmd.AlettoneDx)
	}
}

func Test_TEST11_TestAutomaticiEResetSenzaJoystick(t *testing.T) {
	joy := &mockJoystick{}
	joy.SetState(false) // Nessun joystick collegato
	sink := &mockSink{connected: true}

	cfg := config.DefaultConfig()
	cfg.FlightParams.TravelLimitDeg = 45
	cfg.FlightParams.AileronMode = config.AileronModeInverted
	store := config.NewStore(cfg)

	engine := NewEngine(store, joy, sink)
	engine.TestStepTicks = 1

	engine.StartTest(TestAlettoni)

	var steps []protocol.ServoCommand
	for i := 0; i < 4; i++ {
		engine.Tick()
		cmd, ok := sink.LastCommand()
		if !ok {
			t.Fatalf("tick %d: nessun comando inviato", i)
		}
		steps = append(steps, cmd)
	}

	wantSteps := []protocol.ServoCommand{
		{Timone: 90, Coda: 90, AlettoneSx: 90, AlettoneDx: 90},
		{Timone: 90, Coda: 90, AlettoneSx: 45, AlettoneDx: 135},
		{Timone: 90, Coda: 90, AlettoneSx: 135, AlettoneDx: 45},
		{Timone: 90, Coda: 90, AlettoneSx: 90, AlettoneDx: 90},
	}
	for i, want := range wantSteps {
		if steps[i] != want {
			t.Fatalf("step %d: ottenuto %+v, atteso %+v", i, steps[i], want)
		}
	}

	// Avvia nuovo test e interrompi a metà con Reset (Centro)
	engine.StartTest(TestAlettoni)
	engine.Tick() // 90
	engine.Tick() // 45/135
	engine.ResetCenter()

	last, _ := sink.LastCommand()
	wantReset := protocol.ServoCommand{Timone: 90, Coda: 90, AlettoneSx: 90, AlettoneDx: 90}
	if last != wantReset {
		t.Fatalf("dopo ResetCenter atteso %+v, ottenuto %+v", wantReset, last)
	}
	if engine.IsTestActive() {
		t.Fatal("dopo ResetCenter il test automatico deve risultare fermo")
	}
}

func Test_TEST12_PrioritaJoystickDuranteTestAutomatico(t *testing.T) {
	joy := &mockJoystick{}
	joy.SetState(true, 0.0, 0.0, 0.0)
	sink := &mockSink{connected: true}

	cfg := config.DefaultConfig()
	cfg.Joystick.Alettoni = config.AxisBinding{AxisIndex: 0}
	cfg.Joystick.Coda = config.AxisBinding{AxisIndex: 1}
	cfg.Joystick.Timone = config.AxisBinding{AxisIndex: 2}
	cfg.FlightParams.DeadzonePercent = 2.0
	cfg.FlightParams.TravelLimitDeg = 45
	store := config.NewStore(cfg)

	engine := NewEngine(store, joy, sink)
	engine.TestStepTicks = 1

	engine.StartTest(TestCoda)
	engine.Tick() // Step 0: 90°

	// Micro-movimento dentro la deadzone (0.01 <= 0.02): il test NON deve interrompersi
	joy.SetState(true, 0.0, 0.01, 0.0)
	engine.Tick() // Step 1 del Test Coda: Min = 45°
	if !engine.IsTestActive() {
		t.Fatal("un movimento dentro la deadzone non deve interrompere il test")
	}
	cmd, _ := sink.LastCommand()
	if cmd.Coda != 45 {
		t.Fatalf("Coda durante test = %d, atteso 45", cmd.Coda)
	}

	// Movimento intenzionale oltre la deadzone (0.35 > 0.02): interrompe subito il test
	joy.SetState(true, 0.0, 0.35, 0.0)
	engine.Tick()
	if engine.IsTestActive() {
		t.Fatal("movimento oltre la deadzone deve interrompere immediatamente il test")
	}
	cmd, _ = sink.LastCommand()
	if cmd.Coda <= 90 {
		t.Fatalf("dopo priorità joystick la Coda deve seguire il comando positivo (>90), ottenuto %d", cmd.Coda)
	}
}

func Test_TEST13_FailsafePerditaJoystick(t *testing.T) {
	joy := &mockJoystick{}
	joy.SetState(true, 0.5, -0.5, 0.0)
	sink := &mockSink{connected: true}

	cfg := config.DefaultConfig()
	cfg.Joystick.Alettoni = config.AxisBinding{AxisIndex: 0}
	cfg.Joystick.Coda = config.AxisBinding{AxisIndex: 1}
	cfg.Joystick.Timone = config.AxisBinding{AxisIndex: 2}
	store := config.NewStore(cfg)

	engine := NewEngine(store, joy, sink)
	engine.Tick() // Joystick connesso e attivo

	if !engine.Status().JoystickConnected {
		t.Fatal("atteso semaforo joystick verde")
	}

	// Il joystick si disconnette all'improvviso
	joy.SetState(false)
	engine.Tick()

	status := engine.Status()
	if status.JoystickConnected {
		t.Fatal("atteso semaforo joystick rosso dopo disconnessione")
	}
	if !status.SoftwareFailsafe {
		t.Fatal("atteso SoftwareFailsafe attivo alla perdita del joystick")
	}

	cmd, _ := sink.LastCommand()
	wantFS := protocol.ServoCommand{Timone: 90, Coda: 95, AlettoneSx: 90, AlettoneDx: 90}
	if cmd != wantFS {
		t.Fatalf("comando fail-safe = %+v, atteso %+v", cmd, wantFS)
	}

	// ResetCenter annulla il fail-safe software riportando tutto a 90°
	engine.ResetCenter()
	if engine.Status().SoftwareFailsafe {
		t.Fatal("ResetCenter deve disattivare il fail-safe software")
	}
	cmd, _ = sink.LastCommand()
	wantCenter := protocol.ServoCommand{Timone: 90, Coda: 90, AlettoneSx: 90, AlettoneDx: 90}
	if cmd != wantCenter {
		t.Fatalf("dopo ResetCenter atteso %+v, ottenuto %+v", wantCenter, cmd)
	}
}
