# Contesto e Regole del Progetto: Aliante RC

## Architettura
- **Board:** ELEGOO Nano (ATmega328P) — Firmware in C++ (`firmware/`)
- **Ground Station:** Applicazione su macOS — Software in Go (`go-app/`)
- **Documentazione e Requisiti:** Cartelle `specs/` (`02_REQUISITI.md`, `03_CASI_DI_TEST.md`) e `docs/`

## Regole di Sviluppo (Test-Driven)
1. Ogni nuova funzionalità deve partire da un requisito scritto in `specs/02_REQUISITI.md` (e allineato con `docs/requisiti.md`).
2. Prima di scrivere il codice, genera sempre i casi di test (unit test in Go o scenari di test Wokwi/C++).
3. Non modificare mai i pin hardware definiti in `docs/hardware.md` senza aggiornare prima la documentazione.
4. Usa nomi di variabili e commenti chiari in italiano o inglese coerente.
