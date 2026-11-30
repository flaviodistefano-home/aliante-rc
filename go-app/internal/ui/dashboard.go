package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"aliante-rc/go-app/internal/flight"
)

var (
	colorGreen = color.NRGBA{R: 34, G: 197, B: 94, A: 255}
	colorRed   = color.NRGBA{R: 239, G: 68, B: 68, A: 255}
)

type dashboardView struct {
	ctrl *AppController
	root fyne.CanvasObject

	arduinoLight  *canvas.Circle
	arduinoLabel  *widget.Label
	joystickLight *canvas.Circle
	joystickLabel *widget.Label

	failsafeBanner *widget.Label
	testBanner     *widget.Label

	lblTimone     *widget.Label
	lblCoda       *widget.Label
	lblAlettoneSx *widget.Label
	lblAlettoneDx *widget.Label
}

func newDashboardView(ctrl *AppController) *dashboardView {
	v := &dashboardView{ctrl: ctrl}

	v.arduinoLight = newStatusCircle()
	v.arduinoLabel = widget.NewLabel("Arduino: Non connesso")
	arduinoCard := widget.NewCard("Stato Arduino (USB)", "", container.NewHBox(
		container.NewGridWrap(fyne.NewSize(18, 18), v.arduinoLight),
		v.arduinoLabel,
		layout.NewSpacer(),
		widget.NewButton("Re-connect", func() { ctrl.ReconnectArduinoAsync() }),
		widget.NewButton("Configura", func() { ctrl.ShowArduinoConfig() }),
	))

	v.joystickLight = newStatusCircle()
	v.joystickLabel = widget.NewLabel("Joystick: Non collegato")
	joystickCard := widget.NewCard("Stato Joystick / Gamepad", "", container.NewHBox(
		container.NewGridWrap(fyne.NewSize(18, 18), v.joystickLight),
		v.joystickLabel,
		layout.NewSpacer(),
		widget.NewButton("Re-connect", func() { ctrl.ReconnectJoystick() }),
		widget.NewButton("Configura", func() { ctrl.ShowJoystickConfig() }),
	))

	statusRow := container.NewGridWithColumns(2, arduinoCard, joystickCard)

	v.failsafeBanner = widget.NewLabel("FAIL-SAFE ATTIVO: Joystick scollegato — Coda impostata a 95° (cabrata sicura)")
	v.failsafeBanner.Importance = widget.DangerImportance
	v.failsafeBanner.Hide()

	v.testBanner = widget.NewLabel("")
	v.testBanner.Importance = widget.WarningImportance
	v.testBanner.Hide()

	v.lblTimone = newTelemetryValueLabel("90°")
	v.lblCoda = newTelemetryValueLabel("90°")
	v.lblAlettoneSx = newTelemetryValueLabel("90°")
	v.lblAlettoneDx = newTelemetryValueLabel("90°")

	telemetryGrid := container.NewGridWithColumns(4,
		widget.NewCard("Timone (D3)", "Asse Z", container.NewCenter(v.lblTimone)),
		widget.NewCard("Coda / Equil. (D5)", "Asse Y", container.NewCenter(v.lblCoda)),
		widget.NewCard("Alettone Sx (D6)", "Asse X", container.NewCenter(v.lblAlettoneSx)),
		widget.NewCard("Alettone Dx (D9)", "Asse X", container.NewCenter(v.lblAlettoneDx)),
	)
	telemetryCard := widget.NewCard("Telemetria Comandi Live (Gradi inviati ai servi)", "", telemetryGrid)

	btnTestCoda := widget.NewButton("Test Coda", func() {
		ctrl.engine.StartTest(flight.TestCoda)
	})
	btnTestTimone := widget.NewButton("Test Timone", func() {
		ctrl.engine.StartTest(flight.TestTimone)
	})
	btnTestAlettoni := widget.NewButton("Test Alettoni", func() {
		ctrl.engine.StartTest(flight.TestAlettoni)
	})
	btnReset := widget.NewButton("Reset (Centro)", func() {
		ctrl.engine.ResetCenter()
	})
	btnReset.Importance = widget.HighImportance

	testsCard := widget.NewCard(
		"Test Automatici Servi (senza joystick — movimento joystick interrompe)",
		"",
		container.NewGridWithColumns(4, btnTestCoda, btnTestTimone, btnTestAlettoni, btnReset),
	)

	v.root = container.NewVBox(
		statusRow,
		v.failsafeBanner,
		v.testBanner,
		telemetryCard,
		testsCard,
	)
	return v
}

func (v *dashboardView) UpdateStatus(st flight.EngineStatus) {
	cfg := v.ctrl.store.Get()

	if st.ArduinoConnected {
		v.arduinoLight.FillColor = colorGreen
		info := v.ctrl.serial.CurrentInfo()
		name := info.Port
		if cfg.Arduino.Alias != "" {
			name = fmt.Sprintf("%s (%s)", cfg.Arduino.Alias, info.Port)
		}
		v.arduinoLabel.SetText("Connesso: " + name)
	} else {
		v.arduinoLight.FillColor = colorRed
		v.arduinoLabel.SetText("Non connesso")
	}
	v.arduinoLight.Refresh()

	if st.JoystickConnected {
		v.joystickLight.FillColor = colorGreen
		label := "Collegato"
		if cfg.Joystick.Alias != "" {
			label = "Collegato: " + cfg.Joystick.Alias
		}
		v.joystickLabel.SetText(label)
	} else {
		v.joystickLight.FillColor = colorRed
		v.joystickLabel.SetText("Non collegato")
	}
	v.joystickLight.Refresh()

	if st.SoftwareFailsafe {
		v.failsafeBanner.Show()
	} else {
		v.failsafeBanner.Hide()
	}

	if st.TestActive {
		v.testBanner.SetText(fmt.Sprintf("Test automatico in corso: %s (muovi il joystick o premi Reset per interrompere)", surfaceName(st.ActiveTestSurface)))
		v.testBanner.Show()
	} else {
		v.testBanner.Hide()
	}

	v.lblTimone.SetText(fmt.Sprintf("%d°", st.LastTelemetry.Timone))
	v.lblCoda.SetText(fmt.Sprintf("%d°", st.LastTelemetry.Coda))
	v.lblAlettoneSx.SetText(fmt.Sprintf("%d°", st.LastTelemetry.AlettoneSx))
	v.lblAlettoneDx.SetText(fmt.Sprintf("%d°", st.LastTelemetry.AlettoneDx))
}

func newStatusCircle() *canvas.Circle {
	c := canvas.NewCircle(colorRed)
	c.Resize(fyne.NewSize(18, 18))
	return c
}

func newTelemetryValueLabel(text string) *widget.Label {
	lbl := widget.NewLabel(text)
	lbl.TextStyle = fyne.TextStyle{Bold: true}
	return lbl
}

func surfaceName(s flight.TestSurface) string {
	switch s {
	case flight.TestCoda:
		return "Equilibratore / Coda"
	case flight.TestTimone:
		return "Timone"
	case flight.TestAlettoni:
		return "Alettoni"
	default:
		return "Servo"
	}
}
