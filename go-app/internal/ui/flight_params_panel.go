package ui

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"aliante-rc/go-app/internal/config"
)

const (
	labelAileronInverted = "Inverted (valori opposti tra Sx e Dx — default)"
	labelAileronUguali   = "Uguali (stesso angolo per montaggi speculari)"
)

type flightParamsPanelView struct {
	ctrl *AppController
	root fyne.CanvasObject

	travelSlider   *widget.Slider
	travelValueLbl *widget.Label

	deadzoneSlider   *widget.Slider
	deadzoneValueLbl *widget.Label

	aileronRadio *widget.RadioGroup

	failsafeSlider   *widget.Slider
	failsafeValueLbl *widget.Label
}

func newFlightParamsPanelView(ctrl *AppController) *flightParamsPanelView {
	v := &flightParamsPanelView{ctrl: ctrl}

	v.travelValueLbl = widget.NewLabel("±45°")
	v.travelSlider = widget.NewSlider(config.MinTravelLimitDeg, config.MaxTravelLimitDeg)
	v.travelSlider.Step = 1
	v.travelSlider.OnChanged = func(val float64) {
		deg := int(math.Round(val))
		v.travelValueLbl.SetText(fmt.Sprintf("±%d° (range %d°–%d°)", deg, 90-deg, 90+deg))
	}

	v.deadzoneValueLbl = widget.NewLabel("2.0%")
	v.deadzoneSlider = widget.NewSlider(config.MinDeadzonePercent, config.MaxDeadzonePercent)
	v.deadzoneSlider.Step = 0.5
	v.deadzoneSlider.OnChanged = func(val float64) {
		v.deadzoneValueLbl.SetText(fmt.Sprintf("%.1f%%", val))
	}

	v.aileronRadio = widget.NewRadioGroup([]string{labelAileronInverted, labelAileronUguali}, nil)

	v.failsafeValueLbl = widget.NewLabel("1000 ms")
	v.failsafeSlider = widget.NewSlider(config.MinFailsafeTimeoutMs, config.MaxFailsafeTimeoutMs)
	v.failsafeSlider.Step = 50
	v.failsafeSlider.OnChanged = func(val float64) {
		v.failsafeValueLbl.SetText(fmt.Sprintf("%d ms", int(math.Round(val))))
	}

	form := widget.NewForm(
		widget.NewFormItem("Limite di corsa servi", container.NewBorder(nil, nil, nil, v.travelValueLbl, v.travelSlider)),
		widget.NewFormItem("Deadzone al centro", container.NewBorder(nil, nil, nil, v.deadzoneValueLbl, v.deadzoneSlider)),
		widget.NewFormItem("Modalità Alettoni", v.aileronRadio),
		widget.NewFormItem("Timeout Fail-safe Arduino", container.NewBorder(nil, nil, nil, v.failsafeValueLbl, v.failsafeSlider)),
	)

	btnSave := widget.NewButton("Salva Parametri", func() {
		v.saveParams()
	})
	btnSave.Importance = widget.HighImportance

	btnDefaults := widget.NewButton("Ripristina Default", func() {
		v.applyFlightParamsToUI(config.DefaultFlightParams())
	})

	actions := container.NewHBox(
		btnSave,
		btnDefaults,
		layout.NewSpacer(),
		widget.NewButton("Torna alla Dashboard", func() { ctrl.ShowDashboard() }),
	)

	v.root = container.NewVBox(
		widget.NewCard("Parametri di Volo e Sicurezza", "", container.NewVBox(form, actions)),
	)
	v.LoadFromStore()
	return v
}

func (v *flightParamsPanelView) LoadFromStore() {
	v.applyFlightParamsToUI(v.ctrl.store.Get().FlightParams)
}

func (v *flightParamsPanelView) applyFlightParamsToUI(fp config.FlightParams) {
	v.travelSlider.SetValue(float64(fp.TravelLimitDeg))
	v.travelSlider.OnChanged(float64(fp.TravelLimitDeg))

	v.deadzoneSlider.SetValue(fp.DeadzonePercent)
	v.deadzoneSlider.OnChanged(fp.DeadzonePercent)

	if fp.AileronMode == config.AileronModeUguali {
		v.aileronRadio.SetSelected(labelAileronUguali)
	} else {
		v.aileronRadio.SetSelected(labelAileronInverted)
	}

	v.failsafeSlider.SetValue(float64(fp.FailsafeTimeoutMs))
	v.failsafeSlider.OnChanged(float64(fp.FailsafeTimeoutMs))
}

func (v *flightParamsPanelView) saveParams() {
	cfg := v.ctrl.store.Get()
	cfg.FlightParams = config.FlightParams{
		TravelLimitDeg:    int(math.Round(v.travelSlider.Value)),
		DeadzonePercent:   v.deadzoneSlider.Value,
		AileronMode:       config.AileronModeInverted,
		FailsafeTimeoutMs: int(math.Round(v.failsafeSlider.Value)),
	}
	if v.aileronRadio.Selected == labelAileronUguali {
		cfg.FlightParams.AileronMode = config.AileronModeUguali
	}

	if err := v.ctrl.store.Set(cfg); err != nil {
		dialog.ShowError(err, v.ctrl.win)
		return
	}
	if err := v.ctrl.store.Save(v.ctrl.configPath); err != nil {
		dialog.ShowError(err, v.ctrl.win)
		return
	}
	v.ctrl.sendFailsafeIfConnected()
	dialog.ShowInformation("Salvato", "Parametri di Volo salvati (e timeout fail-safe inviato ad Arduino se connesso).", v.ctrl.win)
}
