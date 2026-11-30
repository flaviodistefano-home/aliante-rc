package main

import (
	"context"
	"os"
	"path/filepath"

	"aliante-rc/go-app/internal/config"
	"aliante-rc/go-app/internal/flight"
	"aliante-rc/go-app/internal/hardware"
	"aliante-rc/go-app/internal/protocol"
	"aliante-rc/go-app/internal/ui"
)

func main() {
	configPath := defaultConfigPath()
	store := config.NewStore(config.DefaultConfig())

	firstLaunch := false
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		firstLaunch = true
	} else if err := store.Load(configPath); err != nil {
		// Se il file iniziale non è valido, mantiene i default sicuri senza bloccare l'avvio.
		firstLaunch = true
	}

	opener := hardware.NewSerialPortOpener()
	serialMgr := protocol.NewSerialManager(opener)
	defer func() {
		_ = serialMgr.Disconnect()
	}()

	joyProvider, _ := hardware.NewJoystickProvider()
	defer joyProvider.Close()

	engine := flight.NewEngine(store, joyProvider, serialMgr)
	appCtrl := ui.NewAppController(store, configPath, firstLaunch, serialMgr, joyProvider, engine)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	appCtrl.Run(ctx)
}

func defaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "config.json"
	}
	return filepath.Join(dir, "aliante-rc", "config.json")
}
