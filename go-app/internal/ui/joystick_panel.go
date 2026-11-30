package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"aliante-rc/go-app/assets"
	"aliante-rc/go-app/internal/config"
	"aliante-rc/go-app/internal/flight"
)

const unassignedAxisOption = "Non assegnato (neutro 90°)"

type joystickPanelView struct {
	ctrl *AppController
	root fyne.CanvasObject

	deviceSelect *widget.Select
	aliasEntry   *widget.Entry
	statusLabel  *widget.Label

	devices []flight.ControllerDevice

	// Riferimenti live del pannello Calibra (se aperto)
	calibOpen      bool
	calibTimone    *calibRowState
	calibCoda      *calibRowState
	calibAlettoni  *calibRowState
	calibBindings  [3]config.AxisBinding
}

type calibRowState struct {
	axisSelect *widget.Select
	liveLabel  *widget.Label
	reverseChk *widget.Check
}

func newJoystickPanelView(ctrl *AppController) *joystickPanelView {
	v := &joystickPanelView{ctrl: ctrl}

	v.deviceSelect = widget.NewSelect(nil, func(selected string) {
		for _, d := range v.devices {
			if formatDeviceOption(d) == selected {
				_ = ctrl.joy.SelectDevice(d.ID)
				break
			}
		}
	})
	v.deviceSelect.PlaceHolder = "Seleziona un joystick o gamepad PlayStation..."

	btnRefresh := widget.NewButton("Refresh", func() {
		v.RefreshDevices()
	})
	btnReconnect := widget.NewButton("Re-connect", func() {
		ctrl.ReconnectJoystick()
	})

	v.aliasEntry = widget.NewEntry()
	v.aliasEntry.SetPlaceHolder("es. Thrustmaster T16000M / DualSense PS5")

	btnSave := widget.NewButton("Salva", func() {
		cfg := ctrl.store.Get()
		if dev, ok := v.selectedDevice(); ok {
			cfg.Joystick.DeviceID = dev.ID
		}
		cfg.Joystick.Alias = v.aliasEntry.Text
		if err := ctrl.store.Set(cfg); err != nil {
			dialog.ShowError(err, ctrl.win)
			return
		}
		if err := ctrl.store.Save(ctrl.configPath); err != nil {
			dialog.ShowError(err, ctrl.win)
			return
		}
		dialog.ShowInformation("Salvato", "Impostazioni del joystick salvate.", ctrl.win)
	})
	btnSave.Importance = widget.HighImportance

	btnCalibra := widget.NewButton("Calibra", func() {
		v.openCalibrationDialog()
	})

	v.statusLabel = widget.NewLabel("Stato controller: Non collegato")

	form := widget.NewForm(
		widget.NewFormItem("Dispositivo USB/HID", container.NewBorder(nil, nil, nil, container.NewHBox(btnRefresh, btnReconnect), v.deviceSelect)),
		widget.NewFormItem("Alias Joystick", v.aliasEntry),
	)

	actions := container.NewHBox(
		btnSave,
		btnCalibra,
		layout.NewSpacer(),
		widget.NewButton("Torna alla Dashboard", func() { ctrl.ShowDashboard() }),
	)

	v.root = container.NewVBox(
		widget.NewCard("Configurazione Joystick / Gamepad", "", container.NewVBox(form, actions)),
		v.statusLabel,
	)
	v.RefreshDevices()
	return v
}

func (v *joystickPanelView) RefreshDevices() {
	cfg := v.ctrl.store.Get()
	v.aliasEntry.SetText(cfg.Joystick.Alias)

	devices, err := v.ctrl.joy.ListDevices()
	if err != nil {
		v.statusLabel.SetText("Errore lettura controller: " + err.Error())
		return
	}
	v.devices = devices

	options := make([]string, 0, len(devices))
	selectedOption := ""
	for _, d := range devices {
		opt := formatDeviceOption(d)
		options = append(options, opt)
		if d.ID == cfg.Joystick.DeviceID {
			selectedOption = opt
		}
	}
	v.deviceSelect.Options = options
	if selectedOption != "" {
		v.deviceSelect.SetSelected(selectedOption)
		_ = v.ctrl.joy.SelectDevice(cfg.Joystick.DeviceID)
	} else if len(options) > 0 {
		v.deviceSelect.SetSelected(options[0])
		_ = v.ctrl.joy.SelectDevice(devices[0].ID)
	} else {
		v.deviceSelect.ClearSelected()
	}
	v.deviceSelect.Refresh()
}

func (v *joystickPanelView) UpdateLiveValues(snap flight.ControllerSnapshot) {
	if snap.Connected {
		v.statusLabel.SetText(fmt.Sprintf("Stato controller: Collegato (%d assi attivi)", len(snap.Axes)))
	} else {
		v.statusLabel.SetText("Stato controller: Non collegato")
	}

	if !v.calibOpen {
		return
	}
	updateRowLive(v.calibTimone, snap, v.calibBindings[0].AxisIndex)
	updateRowLive(v.calibCoda, snap, v.calibBindings[1].AxisIndex)
	updateRowLive(v.calibAlettoni, snap, v.calibBindings[2].AxisIndex)
}

func (v *joystickPanelView) openCalibrationDialog() {
	cfg := v.ctrl.store.Get()
	v.calibBindings = [3]config.AxisBinding{
		cfg.Joystick.Timone,
		cfg.Joystick.Coda,
		cfg.Joystick.Alettoni,
	}

	axisOptions := v.buildAxisOptions()

	rowTimone, timoneState := v.newCalibRow(
		"Timone di direzione (Imbardata)",
		assets.TimoneResource,
		axisOptions,
		v.calibBindings[0],
		func(b config.AxisBinding) { v.calibBindings[0] = b },
	)
	rowCoda, codaState := v.newCalibRow(
		"Equilibratore / Coda (Beccheggio)",
		assets.CodaResource,
		axisOptions,
		v.calibBindings[1],
		func(b config.AxisBinding) { v.calibBindings[1] = b },
	)
	rowAlettoni, alettoniState := v.newCalibRow(
		"Alettone destro e sinistro (Rollio)",
		assets.AlettoniResource,
		axisOptions,
		v.calibBindings[2],
		func(b config.AxisBinding) { v.calibBindings[2] = b },
	)

	v.calibTimone = timoneState
	v.calibCoda = codaState
	v.calibAlettoni = alettoniState
	v.calibOpen = true

	var d dialog.Dialog
	saveBtn := widget.NewButton("Salva Calibrazione", func() {
		updated := v.ctrl.store.Get()
		updated.Joystick.Timone = v.calibBindings[0]
		updated.Joystick.Coda = v.calibBindings[1]
		updated.Joystick.Alettoni = v.calibBindings[2]
		if dev, ok := v.selectedDevice(); ok {
			updated.Joystick.DeviceID = dev.ID
		}
		if err := v.ctrl.store.Set(updated); err != nil {
			dialog.ShowError(err, v.ctrl.win)
			return
		}
		if err := v.ctrl.store.Save(v.ctrl.configPath); err != nil {
			dialog.ShowError(err, v.ctrl.win)
			return
		}
		v.calibOpen = false
		if d != nil {
			d.Hide()
		}
		dialog.ShowInformation("Calibrazione salvata", "Mappatura assi e opzioni Reverse salvate in config.json.", v.ctrl.win)
	})
	saveBtn.Importance = widget.HighImportance

	content := container.NewVBox(
		rowTimone,
		widget.NewSeparator(),
		rowCoda,
		widget.NewSeparator(),
		rowAlettoni,
		widget.NewSeparator(),
		container.NewHBox(layout.NewSpacer(), saveBtn),
	)

	d = dialog.NewCustom("Calibrazione Assi (Joystick / Gamepad PlayStation)", "Chiudi", container.NewVScroll(content), v.ctrl.win)
	d.SetOnClosed(func() {
		v.calibOpen = false
	})
	d.Resize(fyne.NewSize(820, 560))
	d.Show()
}

func (v *joystickPanelView) newCalibRow(
	title string,
	svgRes fyne.Resource,
	axisOptions []string,
	initial config.AxisBinding,
	onChange func(config.AxisBinding),
) (fyne.CanvasObject, *calibRowState) {
	img := canvas.NewImageFromResource(svgRes)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(180, 90))

	current := initial
	state := &calibRowState{
		liveLabel: widget.NewLabel("Live: 0.00"),
	}

	state.axisSelect = widget.NewSelect(axisOptions, func(opt string) {
		current.AxisIndex = parseAxisOption(opt)
		onChange(current)
	})
	state.axisSelect.SetSelected(selectAxisOption(axisOptions, initial.AxisIndex))

	state.reverseChk = widget.NewCheck("Reverse", func(checked bool) {
		current.Reverse = checked
		onChange(current)
	})
	state.reverseChk.SetChecked(initial.Reverse)

	controls := container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(
			widget.NewLabel("Asse:"),
			state.axisSelect,
			state.reverseChk,
			layout.NewSpacer(),
			state.liveLabel,
		),
	)

	row := container.NewBorder(nil, nil, img, nil, controls)
	return row, state
}

func (v *joystickPanelView) buildAxisOptions() []string {
	opts := []string{unassignedAxisOption}
	var labels []string
	if dev, ok := v.selectedDevice(); ok {
		labels = v.ctrl.joy.AxisLabels(dev.ID)
		if len(labels) == 0 && dev.AxisCount > 0 {
			for i := 0; i < dev.AxisCount; i++ {
				labels = append(labels, fmt.Sprintf("Asse %d", i))
			}
		}
	}
	if len(labels) == 0 {
		labels = []string{"X", "Y", "Z", "Rx", "Ry", "Rz"}
	}
	for i, lbl := range labels {
		opts = append(opts, fmt.Sprintf("Asse %d (%s)", i, lbl))
	}
	return opts
}

func (v *joystickPanelView) selectedDevice() (flight.ControllerDevice, bool) {
	sel := v.deviceSelect.Selected
	for _, d := range v.devices {
		if formatDeviceOption(d) == sel {
			return d, true
		}
	}
	return flight.ControllerDevice{}, false
}

func formatDeviceOption(d flight.ControllerDevice) string {
	return fmt.Sprintf("%s (%d assi) [%s]", d.Name, d.AxisCount, d.ID)
}

func parseAxisOption(opt string) int {
	if opt == "" || opt == unassignedAxisOption {
		return config.AxisUnassigned
	}
	fields := strings.Fields(opt)
	if len(fields) >= 2 && fields[0] == "Asse" {
		if idx, err := strconv.Atoi(fields[1]); err == nil {
			return idx
		}
	}
	return config.AxisUnassigned
}

func selectAxisOption(options []string, axisIndex int) string {
	if axisIndex < 0 {
		return unassignedAxisOption
	}
	prefix := fmt.Sprintf("Asse %d ", axisIndex)
	for _, opt := range options {
		if strings.HasPrefix(opt, prefix) {
			return opt
		}
	}
	return unassignedAxisOption
}

func updateRowLive(row *calibRowState, snap flight.ControllerSnapshot, axisIdx int) {
	if row == nil {
		return
	}
	if !snap.Connected || axisIdx < 0 || axisIdx >= len(snap.Axes) {
		row.liveLabel.SetText("Live: 0.00 (neutro)")
		return
	}
	row.liveLabel.SetText(fmt.Sprintf("Live: %+.2f", snap.Axes[axisIdx]))
}
