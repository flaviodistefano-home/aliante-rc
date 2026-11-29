# Requisiti Funzionali - Aliante RC

## REQ-001: Mappatura Comandi di Volo (Ground Station -> Aliante)
- **Descrizione:** Il sistema deve convertire gli assi del joystick in angoli per i servocomandi.
- **Criteri di accettazione:**
  - Valore input joystick: da `-100` (tutto a sinistra/giù) a `+100` (tutto a destra/su), con `0` al centro.
  - Valore output servo: da `0` a `180` gradi, con `90` gradi come posizione neutra centrale.
  - La conversione deve essere lineare e arrotondata all'intero più vicino.

## REQ-002: Procedura di Failsafe (Perdita Segnale Radio)
- **Descrizione:** Se l'aliante non riceve pacchetti radio validi dalla Ground Station per più di `500 ms`, deve entrare in modalità planata sicura.
- **Criteri di accettazione:**
  - Motore / ESC impostato immediatamente a `0%` (spento).
  - Equilibratore (Elevator) impostato a `95` gradi (leggera cabrata per evitare picchiate).
  - Timone (Rudder) impostato a `90` gradi (neutro).
