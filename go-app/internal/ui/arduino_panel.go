package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"aliante-rc/go-app/internal/protocol"
)

type arduinoPanelView struct {
	ctrl *AppController
	root fyne.CanvasObject

	lblBoard    *widget.Label
	lblFirmware *widget.Label
	lblPort     *widget.Label
	aliasEntry  *widget.Entry
	statusBar   *widget.Label

	btnDetect     *widget.Button
	btnSave       *widget.Button
	btnDisconnect *widget.Button
	btnReconnect  *widget.Button

	detectedValid bool
	detectedInfo  protocol.DeviceInfo
}

func newArduinoPanelView(ctrl *AppController) *arduinoPanelView {
	v := &arduinoPanelView{ctrl: ctrl}

	usbRadio := widget.NewRadioGroup([]string{"USB (Seriale 115200 baud)"}, nil)
	usbRadio.SetSelected("USB (Seriale 115200 baud)")

	btCheck := widget.NewCheck("Bluetooth (Disponibile in v.2)", nil)
	btCheck.Disable()

	connBox := widget.NewCard("Tipo di Collegamento", "", container.NewHBox(usbRadio, btCheck))

	v.lblBoard = widget.NewLabel("-")
	v.lblFirmware = widget.NewLabel("-")
	v.lblPort = widget.NewLabel("-")
	v.aliasEntry = widget.NewEntry()
	v.aliasEntry.SetPlaceHolder("es. Banco Test v1")

	detailsForm := widget.NewForm(
		widget.NewFormItem("Scheda rilevata", v.lblBoard),
		widget.NewFormItem("Versione Firmware", v.lblFirmware),
		widget.NewFormItem("Porta USB", v.lblPort),
		widget.NewFormItem("Alias preferito", v.aliasEntry),
	)
	detailsCard := widget.NewCard("Dettagli Hardware Arduino", "", detailsForm)

	v.btnSave = widget.NewButton("Salva modifiche", func() {
		if !v.detectedValid {
			return
		}
		cfg := ctrl.store.Get()
		cfg.Arduino.Port = v.detectedInfo.Port
		cfg.Arduino.Alias = v.aliasEntry.Text
		cfg.Arduino.ConnectionType = "USB"
		if err := ctrl.store.Set(cfg); err != nil {
			dialog.ShowError(err, ctrl.win)
			return
		}
		if err := ctrl.store.Save(ctrl.configPath); err != nil {
			dialog.ShowError(err, ctrl.win)
			return
		}
		ctrl.sendFailsafeIfConnected()
		dialog.ShowInformation("Salvato", fmt.Sprintf("Arduino salvato su %s.", v.detectedInfo.Port), ctrl.win)
	})
	v.btnSave.Disable()
	v.btnSave.Importance = widget.HighImportance

	v.btnDetect = widget.NewButton("Rileva HW", func() {
		v.detectHardware()
	})

	v.btnDisconnect = widget.NewButton("Disconnetti", func() {
		ctrl.setManualArduinoDisconnect(true)
		_ = ctrl.serial.Disconnect()
		v.detectedValid = false
		v.btnSave.Disable()
		v.UpdateConnectionStatus()
	})

	v.btnReconnect = widget.NewButton("Re-connect", func() {
		v.statusBar.SetText("Stato: Riconnessione in corso... | Collegamento: USB")
		ctrl.ReconnectArduinoAsync()
	})

	btnRow := container.NewHBox(
		v.btnDetect,
		v.btnSave,
		v.btnDisconnect,
		v.btnReconnect,
		layout.NewSpacer(),
		widget.NewButton("Torna alla Dashboard", func() { ctrl.ShowDashboard() }),
	)

	v.statusBar = widget.NewLabel("Stato: Non rilevato | Collegamento: USB")

	v.root = container.NewBorder(
		connBox,
		container.NewVBox(widget.NewSeparator(), v.statusBar),
		nil,
		nil,
		container.NewVBox(detailsCard, btnRow),
	)
	v.RefreshFromStore()
	return v
}

func (v *arduinoPanelView) RefreshFromStore() {
	cfg := v.ctrl.store.Get()
	v.aliasEntry.SetText(cfg.Arduino.Alias)
	if v.ctrl.serial.IsConnected() {
		info := v.ctrl.serial.CurrentInfo()
		v.detectedInfo = info
		v.detectedValid = true
		v.lblBoard.SetText(info.Board)
		v.lblFirmware.SetText(info.Firmware)
		v.lblPort.SetText(info.Port)
		v.btnSave.Enable()
	} else {
		v.lblBoard.SetText("-")
		v.lblFirmware.SetText("-")
		if cfg.Arduino.Port != "" {
			v.lblPort.SetText(cfg.Arduino.Port + " (salvata)")
		} else {
			v.lblPort.SetText("-")
		}
		v.detectedValid = false
		v.btnSave.Disable()
	}
	v.UpdateConnectionStatus()
}

func (v *arduinoPanelView) UpdateConnectionStatus() {
	if v.ctrl.serial.IsConnected() {
		info := v.ctrl.serial.CurrentInfo()
		v.statusBar.SetText(fmt.Sprintf("Stato: Connesso (%s - %s) | Collegamento: USB", info.Board, info.Port))
	} else {
		v.statusBar.SetText("Stato: Non rilevato | Collegamento: USB")
	}
}

func (v *arduinoPanelView) OnReconnectFinished(info protocol.DeviceInfo, err error) {
	if err != nil {
		v.UpdateConnectionStatus()
		return
	}
	v.detectedInfo = info
	v.detectedValid = true
	v.lblBoard.SetText(info.Board)
	v.lblFirmware.SetText(info.Firmware)
	v.lblPort.SetText(info.Port)
	v.btnSave.Enable()
	v.UpdateConnectionStatus()
}

func (v *arduinoPanelView) detectHardware() {
	v.ctrl.setManualArduinoDisconnect(false)
	v.btnDetect.Disable()
	v.statusBar.SetText("Stato: Scansione porte USB in corso (handshake HELLO?)... | Collegamento: USB")

	go func() {
		devices, err := v.ctrl.serial.DetectAll()
		var connectedInfo protocol.DeviceInfo
		if err == nil && len(devices) > 0 {
			connectedInfo, err = v.ctrl.serial.Connect(devices[0].Port)
			if err == nil {
				v.ctrl.sendFailsafeIfConnected()
			}
		}

		fyne.Do(func() {
			v.btnDetect.Enable()
			if err != nil {
				v.detectedValid = false
				v.btnSave.Disable()
				v.UpdateConnectionStatus()
				dialog.ShowError(err, v.ctrl.win)
				return
			}
			if len(devices) == 0 {
				v.detectedValid = false
				v.btnSave.Disable()
				v.lblBoard.SetText("-")
				v.lblFirmware.SetText("-")
				v.lblPort.SetText("-")
				v.statusBar.SetText("Stato: Non rilevato | Collegamento: USB")
				dialog.ShowInformation("Rilevamento completato", "Nessun Arduino compatibile (GLIDER_CTRL) trovato sulle porte USB.", v.ctrl.win)
				return
			}

			v.detectedInfo = connectedInfo
			v.detectedValid = true
			v.lblBoard.SetText(connectedInfo.Board)
			v.lblFirmware.SetText(connectedInfo.Firmware)
			v.lblPort.SetText(connectedInfo.Port)
			v.btnSave.Enable()
			v.UpdateConnectionStatus()
		})
	}()
}
