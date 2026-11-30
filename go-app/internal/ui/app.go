package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"aliante-rc/go-app/internal/config"
	"aliante-rc/go-app/internal/flight"
	"aliante-rc/go-app/internal/protocol"
)

// JoystickController estende flight.JoystickProvider con etichette assi leggibili e chiusura pulita.
type JoystickController interface {
	flight.JoystickProvider
	AxisLabels(deviceID string) []string
	Close()
}

// AppController coordina finestra Fyne, menu, pannelli, riconnessione automatica e motore di volo.
type AppController struct {
	fyneApp     fyne.App
	win         fyne.Window
	store       *config.Store
	configPath  string
	firstLaunch bool

	serial *protocol.SerialManager
	joy    JoystickController
	engine *flight.Engine

	mu                      sync.Mutex
	manualArduinoDisconnect bool
	reconnectingArduino     bool

	tabs              *container.AppTabs
	tabDashboard      *container.TabItem
	tabArduino        *container.TabItem
	tabJoystick       *container.TabItem
	tabFlightParams   *container.TabItem
	dashboard         *dashboardView
	arduinoPanel      *arduinoPanelView
	joystickPanel     *joystickPanelView
	flightParamsPanel *flightParamsPanelView
}

// NewAppController costruisce l'intera interfaccia desktop macOS in Fyne.
func NewAppController(
	store *config.Store,
	configPath string,
	firstLaunch bool,
	serialMgr *protocol.SerialManager,
	joy JoystickController,
	engine *flight.Engine,
) *AppController {
	a := app.NewWithID("it.alianterc.groundstation")
	w := a.NewWindow("Aliante RC - Ground Station v0.1")
	w.Resize(fyne.NewSize(960, 680))

	ctrl := &AppController{
		fyneApp:     a,
		win:         w,
		store:       store,
		configPath:  configPath,
		firstLaunch: firstLaunch,
		serial:      serialMgr,
		joy:         joy,
		engine:      engine,
	}

	ctrl.dashboard = newDashboardView(ctrl)
	ctrl.arduinoPanel = newArduinoPanelView(ctrl)
	ctrl.joystickPanel = newJoystickPanelView(ctrl)
	ctrl.flightParamsPanel = newFlightParamsPanelView(ctrl)

	ctrl.tabDashboard = container.NewTabItem("Dashboard", ctrl.dashboard.root)
	ctrl.tabArduino = container.NewTabItem("Configura Arduino", ctrl.arduinoPanel.root)
	ctrl.tabJoystick = container.NewTabItem("Configura Joystick", ctrl.joystickPanel.root)
	ctrl.tabFlightParams = container.NewTabItem("Parametri di Volo", ctrl.flightParamsPanel.root)

	ctrl.tabs = container.NewAppTabs(
		ctrl.tabDashboard,
		ctrl.tabArduino,
		ctrl.tabJoystick,
		ctrl.tabFlightParams,
	)
	ctrl.tabs.OnSelected = func(item *container.TabItem) {
		switch item {
		case ctrl.tabArduino:
			ctrl.arduinoPanel.RefreshFromStore()
		case ctrl.tabJoystick:
			ctrl.joystickPanel.RefreshDevices()
		case ctrl.tabFlightParams:
			ctrl.flightParamsPanel.LoadFromStore()
		}
	}

	w.SetMainMenu(ctrl.buildMainMenu())
	w.SetContent(ctrl.tabs)
	ctrl.applyStartupConfig()
	return ctrl
}

// Run avvia il motore a 20ms, il loop di riconnessione e mostra la finestra principale.
func (c *AppController) Run(ctx context.Context) {
	c.engine.OnStatus = func(st flight.EngineStatus) {
		snap := c.joy.ReadSnapshot()
		fyne.Do(func() {
			c.dashboard.UpdateStatus(st)
			c.arduinoPanel.UpdateConnectionStatus()
			c.joystickPanel.UpdateLiveValues(snap)
		})
	}

	go c.engine.Run(ctx)
	go c.autoReconnectLoop(ctx)

	if c.firstLaunch {
		fyne.Do(func() {
			dialog.ShowInformation(
				"Benvenuto in Aliante RC",
				"Nessun file config.json trovato: puoi accedere subito alla Dashboard (semafori rossi) oppure configurare Arduino e Joystick dalle schede o dal menu Settings.",
				c.win,
			)
		})
	}

	c.win.ShowAndRun()
}

func (c *AppController) buildMainMenu() *fyne.MainMenu {
	exportItem := fyne.NewMenuItem("Esporta configurazione...", func() {
		d := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, c.win)
				return
			}
			if writer == nil {
				return
			}
			path := writer.URI().Path()
			_ = writer.Close()
			if err := c.store.Export(path); err != nil {
				dialog.ShowError(err, c.win)
				return
			}
			dialog.ShowInformation("Esportazione completata", fmt.Sprintf("Configurazione salvata in:\n%s", filepath.Base(path)), c.win)
		}, c.win)
		d.SetFileName("aliante-config.json")
		d.Show()
	})

	importItem := fyne.NewMenuItem("Importa configurazione...", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, c.win)
				return
			}
			if reader == nil {
				return
			}
			path := reader.URI().Path()
			_ = reader.Close()
			if err := c.store.Import(path); err != nil {
				dialog.ShowError(fmt.Errorf("file non caricabile (configurazione precedente mantenuta): %w", err), c.win)
				return
			}
			_ = c.store.Save(c.configPath)
			c.applyStartupConfig()
			c.arduinoPanel.RefreshFromStore()
			c.joystickPanel.RefreshDevices()
			c.flightParamsPanel.LoadFromStore()
			c.sendFailsafeIfConnected()
			dialog.ShowInformation("Importazione completata", "Configurazione validata e caricata con successo.", c.win)
		}, c.win)
	})

	quitItem := fyne.NewMenuItem("Quit", func() {
		c.fyneApp.Quit()
	})

	fileMenu := fyne.NewMenu("File", exportItem, importItem, fyne.NewMenuItemSeparator(), quitItem)
	settingsMenu := fyne.NewMenu("Settings",
		fyne.NewMenuItem("Configura Arduino", func() { c.ShowArduinoConfig() }),
		fyne.NewMenuItem("Configura Joystick", func() { c.ShowJoystickConfig() }),
		fyne.NewMenuItem("Parametri di Volo", func() { c.ShowFlightParams() }),
	)

	return fyne.NewMainMenu(fileMenu, settingsMenu)
}

func (c *AppController) ShowDashboard() {
	c.tabs.Select(c.tabDashboard)
}

func (c *AppController) ShowArduinoConfig() {
	c.arduinoPanel.RefreshFromStore()
	c.tabs.Select(c.tabArduino)
}

func (c *AppController) ShowJoystickConfig() {
	c.joystickPanel.RefreshDevices()
	c.tabs.Select(c.tabJoystick)
}

func (c *AppController) ShowFlightParams() {
	c.flightParamsPanel.LoadFromStore()
	c.tabs.Select(c.tabFlightParams)
}

func (c *AppController) applyStartupConfig() {
	cfg := c.store.Get()
	if cfg.Joystick.DeviceID != "" {
		_ = c.joy.SelectDevice(cfg.Joystick.DeviceID)
	}
}

func (c *AppController) sendFailsafeIfConnected() {
	if c.serial.IsConnected() {
		ms := c.store.Get().FlightParams.FailsafeTimeoutMs
		_ = c.serial.SendSetFailsafe(ms)
	}
}

// ReconnectArduinoAsync tenta la riconnessione (porta salvata + fallback scansione USB) senza bloccare la UI.
func (c *AppController) ReconnectArduinoAsync() {
	c.mu.Lock()
	if c.reconnectingArduino {
		c.mu.Unlock()
		return
	}
	c.manualArduinoDisconnect = false
	c.reconnectingArduino = true
	c.mu.Unlock()

	savedPort := c.store.Get().Arduino.Port
	go func() {
		defer func() {
			c.mu.Lock()
			c.reconnectingArduino = false
			c.mu.Unlock()
		}()

		info, err := c.serial.ConnectOrReconnect(savedPort)
		if err == nil {
			c.sendFailsafeIfConnected()
		}
		fyne.Do(func() {
			c.arduinoPanel.OnReconnectFinished(info, err)
		})
	}()
}

// ReconnectJoystick aggiorna i dispositivi e seleziona quello salvato (o il primo disponibile).
func (c *AppController) ReconnectJoystick() {
	devices, err := c.joy.ListDevices()
	if err != nil || len(devices) == 0 {
		c.joystickPanel.RefreshDevices()
		return
	}
	savedID := c.store.Get().Joystick.DeviceID
	selected := devices[0].ID
	for _, d := range devices {
		if d.ID == savedID {
			selected = d.ID
			break
		}
	}
	_ = c.joy.SelectDevice(selected)
	c.joystickPanel.RefreshDevices()
}

func (c *AppController) setManualArduinoDisconnect(v bool) {
	c.mu.Lock()
	c.manualArduinoDisconnect = v
	c.mu.Unlock()
}

func (c *AppController) autoReconnectLoop(ctx context.Context) {
	// Primo tentativo rapido all'avvio se esiste una porta salvata
	if c.store.Get().Arduino.Port != "" {
		c.ReconnectArduinoAsync()
	}

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			manualOff := c.manualArduinoDisconnect
			busy := c.reconnectingArduino
			c.mu.Unlock()

			if !manualOff && !busy && !c.serial.IsConnected() && c.store.Get().Arduino.Port != "" {
				c.ReconnectArduinoAsync()
			}

			// Se il joystick configurato è stato ricollegato, assicura la selezione attiva
			cfg := c.store.Get()
			if cfg.Joystick.DeviceID != "" {
				snap := c.joy.ReadSnapshot()
				if !snap.Connected {
					_ = c.joy.SelectDevice(cfg.Joystick.DeviceID)
				}
			}
		}
	}
}
