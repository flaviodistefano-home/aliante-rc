# Guida alla Mappatura Comandi e Configurazione Servocomandi
**Configurazione Joystick (3 Assi) su Aliante RC a 4 Servocomandi**

---

## 1. Schema Riepilogativo della Mappatura
Il sistema utilizza un joystick a 3 assi (`X`, `Y`, `Z`) per pilotare le superfici mobili dell'aliante tramite **4 servocomandi indipendenti**: Timone, Piano di coda (Equilibratore), Alettone Sinistro e Alettone Destro.

| Asse Joystick | Movimento Leva | Superficie Mobile | Servocomando | Azione Aerodinamica |
| :--- | :--- | :--- | :--- | :--- |
| **Asse Z (Twist)** | Rotazione impugnatura (Sx / Dx) | Timone di direzione | **1. Timone** | Imbardata (*Yaw*) |
| **Asse Y (Pitch)** | Avanti / Indietro | Equilibratore (coda) | **2. Coda** | Beccheggio (*Pitch*) |
| **Asse X (Roll)** | Destra / Sinistra | Alettone Sinistro | **3. Alettone Sx** | Rollio (*Roll*) - opposto a Dx |
| **Asse X (Roll)** | Destra / Sinistra | Alettone Destro | **4. Alettone Dx** | Rollio (*Roll*) - opposto a Sx |

---

## 2. Comandi di Volo e Risposta delle Superfici

### 2.1 Imbardata – Timone di Direzione (Asse Z)
* **Guida visiva:** `../go-app/assets/joystick-timone.svg`
* **Comando sul joystick:** Ruota l'impugnatura sul proprio asse verticale verso destra o verso sinistra (movimento *twist*).
* **Servocomando collegato:** `Servo 1 (Timone)` posto nella fusoliera/deriva verticale.
* **Rotazione a destra:** Il bordo d'uscita del timone si sposta a destra; il muso dell'aliante ruota a destra sul piano orizzontale.
* **Rotazione a sinistra:** Il bordo d'uscita del timone si sposta a sinistra; il muso ruota a sinistra.

### 2.2 Beccheggio – Piano di Coda / Equilibratore (Asse Y)
* **Guida visiva:** `../go-app/assets/joystick-coda.svg`
* **Comando sul joystick:** Inclina la leva in avanti oppure tirala indietro verso di te.
* **Servocomando collegato:** `Servo 2 (Coda)` che aziona l'equilibratore orizzontale.
* **Leva tirata indietro:** L'equilibratore si alza; il muso sale (**cabrata**) e l'aliante rallenta.
* **Leva spinta in avanti:** L'equilibratore si abbassa; il muso scende (**picchiata**) e l'aliante accelera.

### 2.3 Rollio – Alettoni Sinistro e Destro (Asse X)
* **Guida visiva:** `../go-app/assets/joystick-alettoni.svg`
* **Comando sul joystick:** Inclina la leva lateralmente verso destra o verso sinistra.
* **Servocomandi collegati:** `Servo 3 (Alettone Sx)` e `Servo 4 (Alettone Dx)` lavorano in coppia con deflessione opposta.
* **Leva a destra:** L'alettone destro si alza mentre l'alettone sinistro si abbassa; l'ala destra scende e l'aliante rolla a destra.
* **Leva a sinistra:** L'alettone sinistro si alza mentre l'alettone destro si abbassa; l'ala sinistra scende e l'aliante rolla a sinistra.

---

## 3. Note Tecniche: Mapping Segnali Joystick -> Servocomandi (PWM)
I joystick USB/HID restituiscono valori digitali normalizzati (tipicamente da `-1.0` a `+1.0`, oppure da `0` a `1023` / `-32768` a `+32767`), mentre i servocomandi RC standard richiedono un segnale **PWM** (*Pulse Width Modulation*) a **50 Hz** con impulso compreso tra **`1000 µs`** (minimo), **`1500 µs`** (centro/neutro, equivalente a `90°` meccanici) e **`2000 µs`** (massimo).

| Servocomando | Canale RC | Input Joystick | Impulso PWM (µs) | Direzione / Note Tecniche |
| :--- | :--- | :--- | :--- | :--- |
| **1. Timone** | `CH4` (Rudder) | Asse Z: `Sx -> Centro -> Dx` | `1000 -> 1500 -> 2000` | Invertire segno (`Reverse`) se deflette al contrario. |
| **2. Coda (Equil.)** | `CH2` (Elevator) | Asse Y: `Avanti -> Centro -> Indietro` | `1000 -> 1500 -> 2000` | Leva indietro = bordo uscita SU (cabrata). |
| **3. Alettone Sx** | `CH1` (Aileron 1) | Asse X: `Sx -> Centro -> Dx` | `2000 -> 1500 -> 1000` | Simmetrico al Dx se i servi sono montati speculari. |
| **4. Alettone Dx** | `CH5 / CH6` (Aux) | Asse X: `Sx -> Centro -> Dx` | `2000 -> 1500 -> 1000` | Stesso segno PWM del Sx se montaggio è speculare. |

### 3.1 Regole di Conversione e Miscelazione (2 Servi per gli Alettoni)
* **Formula di mappatura lineare (da asse normalizzato `[-1.0, +1.0]` a PWM):**
  ```text
  PWM = 1500 + (Dir * Valore_Asse * Corsa_Max)
  ```
  dove `Dir` vale `+1` o `-1` per invertire il senso di rotazione e `Corsa_Max` vale tipicamente `400–500 µs` (range risultante `1000–2000 µs`).
* **Gestione dei due servi alari (`Alettone Sx` e `Alettone Dx`):** Sugli alianti i due servocomandi alari sono quasi sempre installati in modo speculare (squadrette entrambe rivolte verso l'esterno o verso la fusoliera). Grazie a questa simmetria meccanica, inviando lo stesso identico segnale PWM ad entrambi i canali (es. `1700 µs` su entrambi), un alettone salirà e l'altro scenderà automaticamente.
* **Differenziale degli alettoni (consigliato per alianti):** Per evitare l'imbardata inversa in virata, è buona norma programmare una corsa maggiore verso l'alto rispetto a quella verso il basso (es. `+100%` corsa a salire, `-60%` corsa a scendere) tramite curva asimmetrica o limite software sui due canali separati.
* **Banda morta (`Deadzone`) e `Sub-Trim`:** Impostare una deadzone del `2%–5%` sugli assi `X`, `Y` e `Z` del joystick (specialmente sull'asse Z *twist*, molto sensibile) per evitare micro-oscillazioni continue dei servi al centro. Usare il `Sub-Trim` (`±50 µs` max) solo per allineare perfettamente al neutro le squadrette dopo il centraggio meccanico.
* **Sicurezza / `Fail-Safe`:** In caso di perdita di segnale tra PC/trasmettitore e ricevente, configurare il fail-safe con alettoni ed equilibratore al neutro (`1500 µs`) o leggermente cabrato/virata dolce per evitare picchiate incontrollate.
