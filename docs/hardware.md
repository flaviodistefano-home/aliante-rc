# Specifiche Hardware - Aliante RC

## Microcontrollore di bordo
- **Scheda:** ELEGOO Nano V3.0 (ATmega328P, 5V, 16MHz)

## Mappatura Pin (Pinout)
- **D3 (PWM):** Servocomando 1 - Timone di Direzione (Rudder)
- **D5 (PWM):** Servocomando 2 - Equilibratore / Coda (Elevator)
- **D6 (PWM):** Servocomando 3 - Alettone Sinistro (Left Aileron)
- **D9 (PWM):** Servocomando 4 - Alettone Destro (Right Aileron)
- **D4 (Digitale, via `Servo.h`):** Motore / ESC (opzionale, previsto in v.5)
- **D10 / D11 (SPI):** Modulo Radio (es. NRF24L01 o LoRa SX1278 868MHz in v.2)
