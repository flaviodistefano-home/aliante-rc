# Casi di Test - Progetto Aliante RC

## Legenda Tipologia e Stato Test
- **[AUTOMATIZZABILE-GO]**: Test unitario o di integrazione eseguibile automaticamente tramite `go test -v ./...`
- **[TEST-FISICO-BANCO]**: Test manuale da eseguire su hardware reale (Arduino Nano + 4 servi SG90 + joystick/gamepad USB)
- **Stati**: `DA-ESEGUIRE` | `PASSATO (vX.Y)` | `FALLITO`

---

## Casi di Test v0.1

### TEST-01 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-01`) — Handshake seriale valido e non valido
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che `[GO-APP]` riconosca un Arduino compatibile e rifiuti porte/dispositivi estranei.
- **DATO** una porta seriale simulata (`io.ReadWriter`) che risponde `GLIDER_CTRL|NANO|FW_0.1\n` al comando `HELLO?\n`,
- **QUANDO** il client seriale esegue l'handshake con timeout `500 ms`,
- **ALLORA** restituisce successo con scheda `NANO` e firmware `FW_0.1`; se invece la porta non risponde entro `500 ms` o risponde `UNKNOWN_DEV\n`, restituisce errore di dispositivo non compatibile.
- **Perché serve:** Controlla in automatico che l'app non si colleghi per sbaglio al dispositivo USB sbagliato.

### TEST-02 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-02`) — Serializzazione comandi `CMD` e `SET_FAILSAFE`
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare il formato esatto dei messaggi inviati verso Arduino.
- **DATO** i 4 angoli target `(Timone=90, Coda=95, AlettoneSx=45, AlettoneDx=135)` e un timeout fail-safe di `1000 ms`,
- **QUANDO** il codificatore di protocollo genera i rispettivi pacchetti,
- **ALLORA** produce esattamente le stringhe `CMD,90,95,45,135\n` e `SET_FAILSAFE,1000\n`.
- **Perché serve:** Assicura che i messaggi abbiano sempre virgole, ordine e formato corretti prima di mandarli ad Arduino.

### TEST-03 `[TEST-FISICO-BANCO]` (Collega: `REQ-03`, `REQ-04`) — Accensione, pinout 4 servi e neutro a `90°`
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che all'avvio di Arduino i 4 servi SG90 siano collegati ai pin giusti e fermi al centro.
- **DATO** Arduino Nano collegato via USB con i 4 servi SG90 su `D3` (Timone), `D5` (Coda), `D6` (Alettone Sx), `D9` (Alettone Dx),
- **QUANDO** Arduino viene alimentato/resettato e successivamente riceve `HELLO?` e `CMD,120,70,45,135` da monitor seriale a `115200 baud`,
- **ALLORA** all'avvio tutti e 4 i servi si posizionano al centro meccanico (`90°`), alla query `HELLO?` risponde `GLIDER_CTRL|NANO|FW_0.1`, e al `CMD` ciascun servo si sposta sull'angolo corrispondente sul pin assegnato.
- **Perché serve:** Conferma sul banco reale che i fili non siano invertiti e che all'accensione nessun servo sbatta a fine corsa.

### TEST-04 `[TEST-FISICO-BANCO]` (Collega: `REQ-04`) — Clamp di sicurezza e messaggi malformati su Arduino
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che Arduino non accetti angoli fuori da `0–180°` né righe corrotte.
- **DATO** Arduino Nano acceso e con i servi posizionati a `90°`,
- **QUANDO** riceve `CMD,250,-30,90,90\n` e subito dopo una riga corrotta `CMD,abc,90\n`,
- **ALLORA** limita i primi due valori a `180°` e `0°` senza bloccare il microcontrollore, e ignora la riga corrotta lasciando invariata l'ultima posizione valida.
- **Perché serve:** Impedisce che un disturbo elettrico sul cavo faccia rompere gli ingranaggi dei servi.

### TEST-05 `[TEST-FISICO-BANCO]` (Collega: `REQ-05`) — Fail-safe hardware Arduino dopo timeout configurabile (`1000 ms`)
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che Arduino entri in cabrata sicura se l'app o il cavo USB smettono di inviare comandi.
- **DATO** Arduino Nano configurato con `SET_FAILSAFE,1000` che sta ricevendo `CMD,110,60,50,130` ogni `20 ms`,
- **QUANDO** l'invio dei pacchetti `CMD` viene interrotto (cavo scollegato o app chiusa),
- **ALLORA** trascorsi `1000 ms` senza pacchetti validi, il servo Coda (`D5`) si porta automaticamente a `95°` e Timone (`D3`), Alettone Sx (`D6`), Alettone Dx (`D9`) tornano a `90°`; alla ripresa dei pacchetti `CMD`, i servi tornano subito a seguire i comandi.
- **Perché serve:** Simula un blocco del computer o un filo staccato e dimostra che l'aliante si mette in sicurezza da solo.

### TEST-06 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-06`) — Persistenza `config.json` e validazione Import con rollback
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare salvataggio, ricaricamento e protezione contro file importati corrotti o non validi.
- **DATO** una configurazione valida attiva in memoria (Alias `"Banco v1"`, Corsa `45`, Deadzone `2`, Alettoni `"inverted"`, FailSafeMs `1000`),
- **QUANDO** si tenta di importare un file JSON malformato o con valori fuori range (es. `Deadzone = -5` o `FailSafeMs = 0`),
- **ALLORA** la funzione di importazione restituisce un errore esplicito e la configurazione attiva in memoria resta invariata uguale a quella precedente; importando invece un file esportato valido, tutti i parametri vengono caricati correttamente.
- **Perché serve:** Evita che un file danneggiato possa cancellare o rovinare le impostazioni già funzionanti.

### TEST-07 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-07`) — Riconnessione automatica Arduino con cambio porta USB
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare il fallback sulla scansione delle porte quando macOS cambia nome alla porta seriale.
- **DATO** una porta salvata `/dev/cu.usbserial-10` che non risponde entro `500 ms` e una seconda porta `/dev/cu.usbserial-20` che risponde `GLIDER_CTRL|NANO|FW_0.1`,
- **QUANDO** viene eseguita la procedura di riconnessione (automatica o tramite `Re-connect`),
- **ALLORA** dopo il timeout sulla porta salvata, l'app scansiona le altre porte disponibili, riconosce `/dev/cu.usbserial-20` e aggiorna la connessione sullo stato `Connesso`.
- **Perché serve:** Simula il caso reale di quando stacchi il cavo e lo reinserisci in un'altra porta USB del Mac.

### TEST-08 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-08`, `REQ-10`) — Calcolo gradi con Deadzone (`2%`), Limite di corsa (`±45°`) e `Reverse`
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare la formula di conversione da asse normalizzato `[-1.0, +1.0]` ad angoli per i servi.
- **DATO** i Parametri di Volo di default (`Corsa = 45°`, `Deadzone = 2%`) e `Reverse = false`,
- **QUANDO** l'asse riceve rispettivamente i valori `0.01` (dentro deadzone), `0.0` (centro), `+1.0` (massimo) e `-1.0` (minimo),
- **ALLORA** i gradi risultanti sono rispettivamente `90°`, `90°`, `135°` e `45°`; con `Reverse = true` e input `+1.0`, il risultato diventa `45°`.
- **Perché serve:** Verifica matematicamente che il centro non tremi e che la squadretta non superi mai l'angolo massimo impostato.

### TEST-09 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-08`, `REQ-10`) — Modalità Alettoni `Inverted` (default) vs `Uguali`
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare la generazione degli angoli dei due alettoni in base alla configurazione scelta.
- **DATO** un comando sull'asse X (`Roll`) che produce uno spostamento di `+30°` rispetto al centro (`90°`),
- **QUANDO** la Modalità Alettoni è impostata su `Inverted` e poi su `Uguali`,
- **ALLORA** in `Inverted` genera `(AlettoneSx=120°, AlettoneDx=60°)` (valori opposti), mentre in `Uguali` genera `(AlettoneSx=120°, AlettoneDx=120°)`.
- **Perché serve:** Controlla che i due servi alari lavorino nel verso giusto sia per montaggi dritti che speculari.

### TEST-10 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-09`, `REQ-10`) — Controller senza asse Z (es. Gamepad / Joystick 2 assi)
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che l'assenza dell'asse Z non impedisca l'uso e lasci il Timone al centro.
- **DATO** una calibrazione in cui Equilibratore e Alettoni sono associati ad assi validi di un gamepad PlayStation mentre il Timone è impostato su `Non assegnato`,
- **QUANDO** vengono letti movimenti sugli assi X e Y del controller,
- **ALLORA** la calibrazione è valida e salvabile, Coda e Alettoni rispondono ai movimenti e il valore calcolato per il Timone resta sempre fisso a `90°`.
- **Perché serve:** Permette di provare Coda e Alettoni anche usando un controller senza rotazione del polso.

### TEST-11 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-12`) — Sequenza Test Automatici e `Reset (Centro)` senza Joystick
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che i test automatici e il pulsante `Reset (Centro)` funzionino anche senza joystick e rispettino i Parametri di Volo.
- **DATO** nessun joystick collegato, Arduino simulato connesso e `Corsa = 45°`, `Modalità Alettoni = Inverted`,
- **QUANDO** viene avviato `Test Alettoni` e poi interrotto a metà con `Reset (Centro)`,
- **ALLORA** durante il test l'app genera i passi `90° -> (45°/135°) -> (135°/45°) -> 90°` e, al clic su `Reset (Centro)`, ferma subito la sequenza inviando `CMD,90,90,90,90`.
- **Perché serve:** Garantisce di poter testare i servi sulla scrivania anche senza joystick e di avere un tasto di stop immediato.

### TEST-12 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-13`) — Priorità Joystick durante un Test Automatico (con soglia Deadzone)
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare che muovere la leva fermi subito il test automatico, ignorando però i micro-tremori nella deadzone.
- **DATO** un test automatico `Test Coda` in esecuzione con `Deadzone = 2%`,
- **QUANDO** prima arriva un micro-movimento del joystick dentro la deadzone (`0.01`) e poi un movimento intenzionale oltre la deadzone (`0.35`),
- **ALLORA** il micro-movimento `0.01` viene ignorato lasciando proseguire il test, mentre il movimento `0.35` interrompe all'istante il test e restituisce il controllo al joystick.
- **Perché serve:** Assicura che il pilota possa riprendere il controllo all'istante senza che una piccola vibrazione fermi il test per sbaglio.

### TEST-13 `[AUTOMATIZZABILE-GO]` (Collega: `REQ-13`) — Fail-safe software su perdita improvvisa del Joystick
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare l'invio della cabrata sicura quando il joystick si scollega durante l'uso.
- **DATO** la Dashboard con Arduino e Joystick entrambi connessi mentre il pilota sta inviando comandi,
- **QUANDO** il joystick viene disconnesso improvvisamente,
- **ALLORA** il semaforo Joystick diventa Rosso e `[GO-APP]` invia ad Arduino `CMD,90,95,90,90` (Coda a `95°`, altri a `90°`) finché il joystick non si riconnette o l'utente non preme `Reset (Centro)` o un pulsante di Test.
- **Perché serve:** Mette i servi in assetto di planata sicura nel momento esatto in cui il joystick si stacca dal Mac.

### TEST-14 `[TEST-FISICO-BANCO]` (Collega: `REQ-01`..`REQ-13`) — Collaudo completo end-to-end su banco USB (Joystick + Gamepad PlayStation)
- **Stato:** `DA-ESEGUIRE`
- **Scopo:** Verificare l'intera catena reale su macOS (`App Go Fyne -> USB 115200 -> Arduino Nano -> 4 SG90`) con latenza percepita `< 50 ms`.
- **DATO** l'app Go avviata su macOS con Arduino Nano e 4 servi SG90 collegati via USB,
- **QUANDO** si eseguono in sequenza: rilevamento Arduino + alias, calibrazione sia di un joystick 3 assi che di un controller PlayStation, prova live di tutte le superfici, verifica della telemetria in gradi, `Test Coda` interrotto dal joystick, stacco del joystick (verifica `95°` sulla Coda) e stacco USB Arduino (verifica fail-safe `95°` dopo `1000 ms`),
- **ALLORA** tutti i semafori, le guide SVG, i parametri di volo, la latenza di movimento, la priorità del joystick e entrambi i fail-safe (software e firmware) funzionano come previsto senza crash.
- **Perché serve:** È la prova generale dal vivo prima di passare alla fase v.2 con la radio LoRa e i sensori di bordo!
