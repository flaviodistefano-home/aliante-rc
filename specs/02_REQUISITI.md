# Requisiti Funzionali - Progetto Aliante RC

## Legenda Componenti e Stati
- **[ARDUINO]**: Firmware a bordo dell'aliante o stazione a terra (servi, sensori, ricevente/telemetria)
- **[GO-APP]**: Applicazione desktop macOS (interfaccia Fyne, lettura joystick, configurazione, telemetria)
- **[PROTOCOLLO]**: Formato e regole dei messaggi scambiati tra Arduino e l'app Go
- **Stati**: `TODO` (da sviluppare) | `IN-PROGRESS` (in corso) | `DONE (vX.Y)` (completato e testato)

## Riferimenti Tecnici Obbligatori
- Vedere `01_IDEE_GREZZE.md` per roadmap e vincoli hardware/software.
- Vedere `MAPPATURA_COMANDI_SERVI.md` per assi joystick (X, Y, Z), 4 servocomandi indipendenti, segnali PWM (1000-1500-2000 µs), deadzone e fail-safe.
- Vedere `../docs/hardware.md` per il pinout ufficiale su Arduino Nano (`D3` Timone, `D5` Coda, `D6` Alettone Sx, `D9` Alettone Dx).

---

## Requisiti v0.1 (Banco USB: App Go + Arduino Nano + 4 Servi SG90)

### REQ-01 `[PROTOCOLLO]` Handshake di identificazione USB
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** L'app Go apre una porta seriale USB a `115200 baud` per verificare se è collegato l'Arduino dell'aliante.
- **Comportamento atteso:**
  - `[GO-APP]` invia la stringa `HELLO?\n`.
  - `[ARDUINO]` risponde con `GLIDER_CTRL|NANO|FW_0.1\n`.
  - `[GO-APP]` considera valido il dispositivo solo se riceve la risposta con prefisso `GLIDER_CTRL|` entro `500 ms`; in caso contrario o se riceve testo diverso, considera la porta non compatibile.
- **Perché serve:** Impedisce all'app di mandare comandi al dispositivo sbagliato (come cuffie Bluetooth o altri strumenti collegati al Mac).

### REQ-02 `[PROTOCOLLO]` Formato comandi servi in gradi e configurazione fail-safe
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Invio continuo dei comandi di volo/test oppure aggiornamento del timeout di fail-safe.
- **Comportamento atteso:**
  - Comunicazione seriale USB a `115200 baud` con righe terminate da `\n` e latenza end-to-end target `< 30–50 ms` (invio periodico ogni ~`20 ms`).
  - **Comando posizione 4 servi:** `CMD,<timone>,<coda>,<alettone_sx>,<alettone_dx>\n` dove ogni valore è un intero in **gradi** (`0`–`180`, con `90` = centro neutro). Esempio: `CMD,90,95,60,120\n`.
  - **Comando timeout fail-safe:** `SET_FAILSAFE,<millisecondi>\n` (es. `SET_FAILSAFE,1000\n`), inviato da `[GO-APP]` appena stabilita la connessione con Arduino e ogni volta che vengono salvati i *Parametri di Volo*.
- **Perché serve:** Definisce una "lingua comune" chiara e veloce così l'app Mac e Arduino si capiscono senza errori.

### REQ-03 `[ARDUINO]` Inizializzazione pinout e posizione neutra all'accensione
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Accensione o reset della scheda Arduino Nano.
- **Comportamento atteso:**
  - Configura la seriale USB a `115200 baud`.
  - Collega i 4 servocomandi secondo `docs/hardware.md`: `D3` (Timone), `D5` (Coda / Equilibratore), `D6` (Alettone Sinistro), `D9` (Alettone Destro).
  - Porta immediatamente tutti e 4 i servi alla posizione neutra di **`90°`**.
- **Perché serve:** Evita che all'accensione le superfici mobili dell'aliante vadano di colpo a fine corsa rischiando di rompere le squadrette.

### REQ-04 `[ARDUINO]` Gestione handshake e attuazione comandi `CMD`
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Ricezione di una riga completa sulla porta seriale USB.
- **Comportamento atteso:**
  - Se riceve `HELLO?`, risponde immediatamente con `GLIDER_CTRL|NANO|FW_0.1\n`.
  - Se riceve `CMD,<t>,<c>,<asx>,<adx>` con 4 interi validi, limita ciascun valore nell'intervallo sicuro `0`–`180` (*clamp*) e aggiorna la posizione dei 4 servi, azzerando il timer del fail-safe.
  - Se riceve `SET_FAILSAFE,<ms>` con un valore valido (`>= 200 ms`), aggiorna la soglia di timeout fail-safe in memoria (default all'avvio: `1000 ms`).
  - Messaggi malformati o incompleti vengono ignorati senza bloccare il loop né spostare i servi in modo casuale.
- **Perché serve:** Protegge i servi da comandi sbagliati o disturbati sul cavo e garantisce risposte sempre rapide.

### REQ-05 `[ARDUINO]` Fail-safe automatico per perdita segnale USB/app
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Trascorre più tempo del timeout configurato (`SET_FAILSAFE`, default **`1000 ms`**) senza ricevere alcun comando `CMD` valido.
- **Comportamento atteso:**
  - Arduino entra automaticamente in stato fail-safe impostando:
    - Coda (Equilibratore, `D5`) = **`95°`** (leggera cabrata sicura)
    - Timone (`D3`), Alettone Sinistro (`D6`), Alettone Destro (`D9`) = **`90°`** (neutro).
  - Appena torna a ricevere un comando `CMD` valido, Arduino esce istantaneamente dal fail-safe e applica il nuovo comando.
- **Perché serve:** Se l'app sul Mac si blocca o si stacca un filo, l'aliante non va in picchiata ma si mette da solo in assetto dolce e sicuro.

### REQ-06 `[GO-APP]` Avvio, configurazione persistente (`config.json`) e Menu macOS
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Avvio dell'applicazione Go/Fyne su macOS o uso del menu `File` / `Settings`.
- **Comportamento atteso:**
  - All'avvio cerca e carica `config.json` (porta/alias Arduino, dispositivo/alias Joystick, mappatura assi/reverse e Parametri di Volo).
  - Se `config.json` non esiste al primo avvio, mostra una guida iniziale alla configurazione, ma **permette comunque di accedere alla Dashboard** (con i semafori rossi sui dispositivi mancanti).
  - **Menu `File`:** `Esporta configurazione`, `Importa configurazione`, `Quit`.
  - **Validazione Import:** prima di applicare un file importato, lo valida (JSON valido, campi obbligatori e intervalli corretti); se non è caricabile, mostra un messaggio di errore chiaro e **conserva intatta la configurazione precedente**.
  - **Menu `Settings`:** `Configura Arduino`, `Configura Joystick`, `Parametri di Volo`.
- **Perché serve:** Permette di salvare le impostazioni per non rifarle ogni volta e protegge l'app da file rovinati.

### REQ-07 `[GO-APP]` Pannello Configura Arduino e riconnessione automatica/manuale
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Apertura di `Settings -> Configura Arduino`, perdita della connessione USB o pressione del tasto `Re-connect`.
- **Comportamento atteso:**
  - Selezione tipo collegamento: `USB` attivo; `Bluetooth` visibile ma disabilitato con nota *"Disponibile in v.2"*.
  - Pulsanti: **Rileva HW** (scansiona le porte seriali disponibili inviando `HELLO?`), **Salva modifiche** (abilitato solo dopo rilevamento di un Arduino valido), **Disconnetti**, **Re-connect**.
  - Area dettagli con scheda, versione firmware, porta rilevata, casella **Alias preferito** e barra di stato inferiore (`Connesso` / `Non rilevato`, `USB`).
  - **Riconnessione automatica e manuale (`Re-connect`):** se la connessione USB cade (o all'avvio con `config.json`), l'app prova prima sulla porta salvata; se non riceve handshake valido entro `500 ms`, scansiona automaticamente tutte le altre porte USB inviando `HELLO?` per ritrovare l'Arduino anche se macOS ha cambiato il nome della porta.
- **Perché serve:** Anche se stacchi e riattacchi il cavo USB cambiando presa, l'app ritrova Arduino da sola senza dover riconfigurare tutto.

### REQ-08 `[GO-APP]` Schermata `Settings -> Parametri di Volo`
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Apertura della voce di menu `Settings -> Parametri di Volo` e salvataggio delle modifiche.
- **Comportamento atteso:**
  - Permette di configurare e salvare in `config.json` i seguenti parametri con i rispettivi valori predefiniti:
    - **Limite di corsa servi:** default **`±45°`** attorno al centro `90°` (range risultante `45°–135°`, configurabile almeno tra `±10°` e `±90°`).
    - **Deadzone al centro:** default **`2%`** della corsa dell'asse joystick (configurabile, es. `0%–15%`).
    - **Modalità Alettoni:** scelta tra **`Inverted`** (default: i due servi ricevono valori opposti rispetto a `90°`, es. `45°` e `135°`) e **`Uguali`** (entrambi ricevono lo stesso angolo per montaggi meccanici speculari).
    - **Timeout Fail-safe Arduino:** default **`1000 ms`** (configurabile, es. `300–5000 ms`).
  - Al salvataggio, se Arduino è connesso, `[GO-APP]` invia subito il nuovo `SET_FAILSAFE,<ms>`.
- **Perché serve:** Raccoglie in un unico posto sicuro tutte le regolazioni di volo e sicurezza, così si possono adattare a diversi modelli di aliante senza cambiare il codice.

### REQ-09 `[GO-APP]` Pannello Configura Joystick / Gamepad e Calibrazione Assi
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Apertura di `Settings -> Configura Joystick` e clic su `Calibra`.
- **Comportamento atteso:**
  - Rileva sia **joystick USB a 3 assi** sia **gamepad (es. controller PlayStation)**.
  - Mostra menu a tendina dei controller rilevati, pulsante **Refresh**, campo **Alias**, pulsante **Salva**, pulsante **Re-connect** e pulsante **Calibra**.
  - **Pannello `Calibra`:** mostra 3 righe (`Timone`, `Equilibratore`, `Alettoni`), ciascuna con:
    - Anteprima SVG contestuale (`joystick-timone.svg`, `joystick-coda.svg`, `joystick-alettoni.svg`).
    - **Menu a tendina manuale** per scegliere quale asse fisico del controller associare alla funzione, compresa l'opzione **`Non assegnato (neutro 90°)`** (obbligatoria per supportare controller senza asse Z/Twist).
    - Valore live dell'asse selezionato.
    - **Checkbox `Reverse`** per invertire il senso di movimento.
    - Pulsante **Salva** in basso per salvare la calibrazione in `config.json`.
- **Perché serve:** Consente di usare sia un joystick da volo sia un gamepad PlayStation, adattando ogni leva alla superficie giusta dell'aliante.

### REQ-10 `[GO-APP]` Calcolo e conversione assi joystick in gradi servo
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Lettura continua degli assi dal joystick/gamepad connesso (ciclo ~`20 ms`).
- **Comportamento atteso:**
  - Normalizza l'input dell'asse nell'intervallo `[-1.0, +1.0]`.
  - Applica la **Deadzone** configurata (default `2%`): se `|valore| <= deadzone`, tratta l'input come `0.0` (centro `90°`); fuori dalla deadzone scala in modo lineare fino agli estremi.
  - Applica `Reverse` (`-1` se attivo, `+1` altrimenti) e il **Limite di corsa** configurato (default `±45°`, cioè `90 ± 45`, arrotondato all'intero più vicino).
  - Se una superficie è impostata su `Non assegnato` (es. asse Z assente), il suo valore è sempre **`90°`**.
  - Per gli alettoni:
    - In modalità **`Inverted`** (default): `Alettone Sx = 90 + delta`, `Alettone Dx = 90 - delta` (valori opposti; l'eventuale `Reverse` inverte entrambi di segno mantenendoli opposti).
    - In modalità **`Uguali`**: `Alettone Sx = Alettone Dx = 90 + delta`.
- **Perché serve:** Trasforma i movimenti della mano in angoli precisi e sicuri per i servi, evitando ronzii al centro e urti a fine corsa.

### REQ-11 `[GO-APP]` Dashboard Principale: Semafori, Re-connect e Telemetria Live
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Apertura della Dashboard principale e aggiornamento in tempo reale di connessioni e comandi.
- **Comportamento atteso:**
  - **Semafori in alto:**
    - **Semaforo Arduino:** Verde se connesso (con handshake valido), Rosso se disconnesso; affiancato dai pulsanti rapidi **Configura** e **Re-connect**.
    - **Semaforo Joystick:** Verde se collegato, Rosso se scollegato; affiancato dai pulsanti rapidi **Configura** e **Re-connect**.
  - **Riquadro Telemetria Comandi Live:** visualizza in tempo reale i **4 valori in gradi** inviati ai servi (`Timone`, `Coda`, `Alettone Sx`, `Alettone Dx`), ad esempio `90°`, `95°`, `45°`, `135°`.
- **Perché serve:** Dà subito a colpo d'occhio la certezza che tutto sia collegato e mostra esattamente quali angoli stanno ricevendo i 4 servocomandi.

### REQ-12 `[GO-APP]` Pannello Test Automatici Servi e `Reset (Centro)`
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Clic dell'utente su `Test Coda`, `Test Timone`, `Test Alettoni` o `Reset (Centro)` nella Dashboard.
- **Comportamento atteso:**
  - I 3 test automatici (`Test Coda`, `Test Timone`, `Test Alettoni`) funzionano anche **senza alcun joystick collegato**, purché Arduino sia connesso.
  - `[GO-APP]` pilota passo-passo la sequenza di test inviando normali pacchetti `CMD`: `Centro (90°) -> Min -> Max -> Centro (90°)`.
  - L'escursione `Min / Max` rispetta il **Limite di corsa** configurato (default `45°–135°`), e `Test Alettoni` rispetta la **Modalità Alettoni** (`Inverted` o `Uguali`).
  - Cliccando **`Reset (Centro)`**, qualsiasi test o stato di fail-safe software in corso viene immediatamente annullato e `[GO-APP]` invia `CMD,90,90,90,90` riportando tutti i 4 servi al centro (`90°`).
- **Perché serve:** Permette di controllare sul banco che cavi e squadrette si muovano bene anche senza tenere il joystick attaccato, e dà un tasto di emergenza per raddrizzare subito tutto.

### REQ-13 `[GO-APP]` Priorità del Joystick sui Test e Fail-safe perdita Joystick
- **Stato:** `TODO (Target: v0.1)`
- **Trigger:** Movimento del joystick oltre la deadzone durante un test automatico, oppure disconnessione improvvisa del joystick mentre era collegato/in uso.
- **Comportamento atteso:**
  - **Priorità Joystick:** se durante un test automatico un asse assegnato del joystick si muove **oltre la deadzone configurata** (default `2%`), `[GO-APP]` interrompe immediatamente la sequenza del test e passa subito al controllo manuale dal joystick. Micro-oscillazioni dentro la deadzone non interrompono il test.
  - **Perdita Joystick:** se il joystick era collegato e si scollega all'improvviso (e nessun test è attivo), `[GO-APP]` entra in fail-safe software inviando ad Arduino **`CMD,90,95,90,90`** (Coda in cabrata a `95°`, altri servi a `90°`) finché il joystick non si riconnette (automaticamente o via `Re-connect`) oppure finché l'utente non preme `Reset (Centro)` o un pulsante di Test.
- **Perché serve:** Garantisce che il pilota abbia sempre il controllo immediato se tocca la leva durante un test e mette l'aliante in cabrata sicura se il joystick si stacca di colpo.
