package config

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_TEST06_PersistenzaEValidazioneImportRollback(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")

	initial := DefaultConfig()
	initial.Arduino.Alias = "Banco v1"
	initial.Arduino.Port = "/dev/cu.usbserial-10"
	initial.FlightParams.TravelLimitDeg = 45
	initial.FlightParams.DeadzonePercent = 2.0
	initial.FlightParams.AileronMode = AileronModeInverted
	initial.FlightParams.FailsafeTimeoutMs = 1000

	store := NewStore(initial)
	if err := store.Save(cfgPath); err != nil {
		t.Fatalf("salvataggio iniziale fallito: %v", err)
	}

	t.Run("rifiuta JSON malformato conservando configurazione precedente", func(t *testing.T) {
		badPath := filepath.Join(dir, "bad.json")
		if err := os.WriteFile(badPath, []byte("{corrotto..."), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := store.Import(badPath); err == nil {
			t.Fatal("atteso errore su JSON malformato")
		}
		got := store.Get()
		if got.Arduino.Alias != "Banco v1" || got.FlightParams.FailsafeTimeoutMs != 1000 {
			t.Fatalf("configurazione precedente alterata dopo import fallito: %+v", got)
		}
	})

	t.Run("rifiuta parametri fuori range conservando configurazione precedente", func(t *testing.T) {
		outOfRange := DefaultConfig()
		outOfRange.Arduino.Alias = "Errato"
		outOfRange.FlightParams.DeadzonePercent = -5
		outOfRange.FlightParams.FailsafeTimeoutMs = 0

		invalidPath := filepath.Join(dir, "invalid_range.json")
		tmpStore := NewStore(outOfRange)
		if err := tmpStore.Save(invalidPath); err != nil {
			t.Fatal(err)
		}

		if err := store.Import(invalidPath); err == nil {
			t.Fatal("atteso errore per parametri fuori range")
		}
		got := store.Get()
		if got.Arduino.Alias != "Banco v1" || got.FlightParams.DeadzonePercent != 2.0 || got.FlightParams.FailsafeTimeoutMs != 1000 {
			t.Fatalf("configurazione precedente alterata dopo validazione fallita: %+v", got)
		}
	})

	t.Run("export e import valido aggiornano la configurazione", func(t *testing.T) {
		exportSrc := DefaultConfig()
		exportSrc.Arduino.Alias = "Aliante Campo"
		exportSrc.FlightParams.TravelLimitDeg = 60
		exportSrc.FlightParams.DeadzonePercent = 4.0
		exportSrc.FlightParams.AileronMode = AileronModeUguali
		exportSrc.FlightParams.FailsafeTimeoutMs = 1200

		exportPath := filepath.Join(dir, "export_valid.json")
		if err := NewStore(exportSrc).Export(exportPath); err != nil {
			t.Fatalf("export fallito: %v", err)
		}
		if err := store.Import(exportPath); err != nil {
			t.Fatalf("import valido fallito: %v", err)
		}
		got := store.Get()
		if got.Arduino.Alias != "Aliante Campo" ||
			got.FlightParams.TravelLimitDeg != 60 ||
			got.FlightParams.DeadzonePercent != 4.0 ||
			got.FlightParams.AileronMode != AileronModeUguali ||
			got.FlightParams.FailsafeTimeoutMs != 1200 {
			t.Fatalf("configurazione importata non corrispondente: %+v", got)
		}
	})
}
