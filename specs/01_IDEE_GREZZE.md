# Specifiche & Roadmap - Progetto Aliante RC

## 1. Roadmap di Sviluppo Incrementale
- **v.1 (Banco & Integrazione Base):** Uso esclusivo di `Arduino Nano` (recuperato da Elegoo Penguin Bot) collegato via **USB** al Mac e servomotori SG90. Nessun modello fisico di aereo, nessun modulo radio, nessun sensore e nessuna batteria esterna. Obiettivo: sviluppare l'app desktop in Go, il firmware base Arduino, il protocollo seriale e la calibrazione del joystick.
- **v.2 (Radio LoRa & Sensori):** Assemblaggio di `Arduino Nano Every` con moduli radio `LoRa 868MHz`, sensore `GY-91` (MPU9250 + BMP280), `UBEC 5V`, sensore tensione batteria e LiPo 2S. L'Arduino Nano v.1 diventa la stazione ricevente a terra collegata via USB al Mac. Estensione del software per telemetria live e comandi via radio.
- **v.3 (Costruzione & Volo):** Acquisto/costruzione del modello di aliante e installazione dell'hardware di bordo.
- **v.4 (FPV / Video):** Aggiunta telecamera e visore live nell'app Go.
- **v.5 (Propulsione - Opzionale):** Aggiunta motore elettrico e controllo ESC.

---

## 2. Vincoli Architetturali e Hardware
- **Sistema Operativo Stazione a Terra:** macOS.
- **Stack Software Terra (`/go-app`):** Linguaggio Go + framework GUI **Fyne** (`fyne.io/fyne/v2`) per interfaccia nativa macOS e supporto nativo SVG.
- **Asset Grafici Calibrazione:** Le guide visive si trovano in `go-app/assets/`:
  - `joystick-timone.svg` (Asse Z / Twist)
  - `joystick-alettoni.svg` (Asse X / Roll)
  - `joystick-coda.svg` (Asse Y / Pitch)
- **Hardware v.1 (Banco):**
  - Scheda: Arduino Nano (ATmega328P) via USB Seriale.
  - Attuatori: Micro-servi SG90 (range meccanico `0°–180°`; **posizione neutra / centro aerodinamico = `90°`**).
- **Hardware in arrivo per v.2 (Consegna entro 12/12/2026):**
  - Ordinati su Amazon: `Arduino Nano Every` (ATmega4809), `2x SX1278 LoRa 868MHz` (RUIZHI con antenne), `5x Logic Level Converter 5V-3.3V`, modulo `GY-91 10DOF` (MPU9250 + BMP280), `UBEC 5V/6V 3A`, sensore tensione `DC 0-25V`, stagno `0.8mm`.
  - Da acquistare in negozio (per v.2/v.3): Batteria LiPo 2S 7.4V 800–850mAh leggera (~30–40g) + caricabatterie bilanciato LiPo 2S.

---

## 3. Requisiti Non Funzionali (NFR)
- **NFR-01 (Bassa latenza):** Limitare al minimo il ritardo (*delay*) tra il movimento fisico del joystick e l'attuazione del comando sul servomotore (obiettivo < 30–50 ms su collegamento USB v.1).

---

## 4. Idee Grezze & Requisiti Funzionali - Target: App v.1

### 4.1 Avvio e Configurazione Persistente
- Al primo avvio, se non esiste un file di configurazione valido (es. `config.json`), l'app guida l'utente alla configurazione di **Arduino** e del **Joystick**.
- L'app salva e ricarica automaticamente le impostazioni (porte, alias, mappatura assi, reverse) da file di configurazione locale.
- **Menu di sistema (macOS):**
  - **File:** `Esporta configurazione`, `Importa configurazione`, `Quit`.
  - **Settings:** `Configura Arduino`, `Configura Joystick`.

### 4.2 Pannello Configurazione Arduino
- L'interfaccia parte vuota con i pulsanti:
  1. **Rileva HW:** Chiede il tipo di collegamento (`USB` attivo; `Bluetooth` visibile ma disabilitato con nota *"Disponibile in v.2"*). Scansiona le porte seriali disponibili ed esegue un **handshake seriale** (es. invia `HELLO?` e legge risposta tipo `GLIDER_CTRL|NANO|FW_0.1`) per identificare il dispositivo.
  2. **Salva modifiche:** Disabilitato finché un Arduino valido non viene rilevato; salva porta, dettagli hardware e alias nel file di configurazione.
  3. **Disconnetti:** Chiude la connessione seriale attiva.
- **Area centrale:** Mostra i dettagli letti dal firmware (nome scheda, versione firmware, porta) e una casella di testo per inserire un **Alias preferito** (es. *"Banco Test v1"*).
- **Barra di stato inferiore:** Mostra lo stato (`Connesso` / `Non rilevato`) e il tipo di collegamento (`USB`).

### 4.3 Pannello Configurazione e Calibrazione Joystick
- **Selezione device:** Menu a tendina (*ComboBox*) con la lista dei controller USB rilevati + pulsante **Refresh** per aggiornare la lista.
- **Dettagli:** Campo di testo per assegnare un **Alias** al joystick, pulsante **Salva** e pulsante **Calibra**.
- **Pannello Calibrazione (aperto dal tasto Calibra):**
  - Permette di mappare 3 movimenti del joystick alle superfici dell'aliante:
    1. **Asse Z (Twist - Rotazione impugnatura Sx/Dx)** → `Timone di direzione` (guida visiva: `joystick-timone.svg`)
    2. **Asse Y (Pitch - Avanti/Indietro)** → `Equilibratore (coda)` (guida visiva: `joystick-coda.svg`)
    3. **Asse X (Roll - Destra/Sinistra)** → `Alettone destro e sinistro` (guida visiva: `joystick-alettoni.svg`)
  - Per ciascuna delle 3 righe mostra:
    - Valore di input **live** letto dal controller.
    - **ComboBox** per associare la funzione (`Timone`, `Equilibratore`, `Alettoni`).
    - **Checkbox `Reverse`** per invertire il senso di rotazione del servo.
    - Anteprima dell'immagine **SVG** corrispondente come guida contestuale per l'utente.
  - Pulsante **Salva** in basso per salvare la mappatura.

### 4.4 Pannello Principale (Dashboard v.1)
- **Indicatori di stato (Semafori in alto):**
  - **Semaforo Arduino:** Verde se connesso; Rosso se disconnesso, con pulsante rapido **Configura** che apre le impostazioni Arduino.
  - **Semaforo Joystick:** Verde se collegato; Rosso se scollegato, con pulsante rapido **Configura** che apre le impostazioni Joystick.
- **Telemetria Comandi Live:** Riquadro che mostra in tempo reale i valori degli assi `X`, `Y`, `Z` convertiti in **gradi di rotazione** inviati ai servi (es. `45° – 135°`, con `90°` = centro).
- **Pannello Test Automatici Servi (senza joystick):**
  - 3 pulsanti dedicati (`Test Coda`, `Test Timone`, `Test Alettoni`) che eseguono una sequenza predefinita di movimento (es. Centro `90°` → Min `45°` → Max `135°` → Centro `90°`) per verificare meccanica e cablaggio.
  - 1 pulsante **Reset (Centro)** che riporta immediatamente tutti i servomotori in posizione neutra (`90°`).
