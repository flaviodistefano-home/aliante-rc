# Guida Rapida ai Prompt - Progetto Aliante RC

Copia e incolla questi comandi nella chat di **Antigravity** (dentro VS Code) seguendo l'ordine delle fasi.

---

### Fase 1: Analizzare una nuova idea (Challenge)
*Quando tu o tuo figlio avete scritto una nuova idea in `01_IDEE_GREZZE.md`:*
> `Leggi @00_RUOLO_ANALISTA.md, @MAPPATURA_COMANDI_SERVI.md e analizza le nuove idee in @01_IDEE_GREZZE.md. Fammi le domande di verifica.`

---

### Fase 2: Confermare e salvare requisiti e test
*Dopo aver risposto alle domande e aver verificato che il riassunto dell'AI sia giusto:*
> `Il riassunto è corretto, confermo. Aggiorna @02_REQUISITI.md e @03_CASI_DI_TEST.md.`

---

### Fase 3: Scrivere il codice per Arduino (solo requisiti TODO)
*Per sviluppare la parte hardware/firmware:*
> `Leggi @02_REQUISITI.md e @MAPPATURA_COMANDI_SERVI.md. Scrivi o aggiorna il codice nella cartella /arduino per soddisfare solo i requisiti [ARDUINO] e [PROTOCOLLO] in stato TODO, senza rompere quelli già DONE.`

---

### Fase 4: Scrivere il codice per l'App Go (solo requisiti TODO)
*Per sviluppare l'applicazione desktop macOS:*
> `Leggi @02_REQUISITI.md e @MAPPATURA_COMANDI_SERVI.md. Scrivi o aggiorna il codice nella cartella /go-app per soddisfare solo i requisiti [GO-APP] e [PROTOCOLLO] in stato TODO, senza rompere quelli già DONE. Separa la logica dalla porta seriale/radio usando interfacce standard (es. io.Reader) così possiamo testarla senza hardware.`

---

### Fase 5: Generare ed eseguire i test automatici in Go
*Subito dopo aver scritto il codice Go, per collaudarlo in automatico:*
> `Leggi @02_REQUISITI.md e @03_CASI_DI_TEST.md. Per ogni test [AUTOMATIZZABILE-GO] collegato ai requisiti in stato TODO, crea i relativi unit test automatici nella cartella /go-app usando il package standard testing. Chiama le funzioni con l'ID del test (es. Test_TEST01_...). Simula i dati in arrivo da Arduino senza richiedere hardware collegato, poi esegui "go test -v ./..." per verificare che passino tutti.`

---

### Fase 6: Chiudere la versione dopo i test fisici sul banco
*Quando i test automatici Go passano e avete provato l'aliante/servi dal vivo:*
> `I test per [INSERISCI ID REQUISITI, es. REQ-01 e REQ-02] sono passati con successo. Aggiorna il loro stato in DONE (v0.1) dentro @02_REQUISITI.md e segna come PASSATO i relativi test in @03_CASI_DI_TEST.md.`

---

### Bonus: Preparare il messaggio per Git
*Prima di fare commit e push per salvare il lavoro:*
> `Controlla le modifiche fatte ai file e scrivimi i comandi git add, git commit (con un messaggio chiaro che riassume cosa abbiamo aggiunto) e git push da lanciare nel terminale.`
