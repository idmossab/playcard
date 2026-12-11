# Panda Land - machine reader firmware

ESP32 DevKit + RC522 card reader + SSD1306 OLED + buzzer.
Step E1: read a card and show its UID. No Wi-Fi yet.

## Files

| File | What it is |
|---|---|
| `platformio.ini` | the PlatformIO project: board `esp32dev`, Arduino, the 3 libraries |
| `src/main.cpp` | the program |
| `diagram.json` | the Wokwi circuit (parts and wires) |
| `wokwi.toml` | tells Wokwi where the built program is |

## Wiring

| Part | Pin | ESP32 GPIO |
|---|---|---|
| RC522 | SDA (chip select) | 4 |
| RC522 | SCK / MOSI / MISO | 18 / 23 / 19 |
| RC522 | RST | 27 |
| RC522 | 3.3V / GND | 3V3 / GND |
| OLED (I2C, 0x3C) | SDA / SCL | 21 / 22 |
| Buzzer | + | 25 |
| LED + 220 Ω (stands for the coin pulse) | | 26 |

## Build

In VS Code with the **PlatformIO** extension: open the `firmware` folder, then click the
check mark (✓ "Build") in the bottom bar.

Or in a terminal, from `firmware/`:

```bash
pio run
```

The result is `.pio/build/esp32dev/firmware.bin` (and `firmware.elf`), which `wokwi.toml` points to.

## Run in Wokwi

1. Install the **Wokwi Simulator** extension in VS Code (the first time it asks for a free license).
2. Build first (see above): Wokwi runs the last build, it does not build by itself.
3. Press **F1** → **Wokwi: Start Simulator**. The circuit opens in a new tab.
4. The screen shows "Panda Land", then "Tap your card".
5. Click the **RC522** reader in the circuit and pick a card: it is "tapped".
   The UID appears on the screen and in the Serial monitor (bottom of the Wokwi tab), with one beep.

## Choose the card UID

Click the RC522: the panel has 6 cards. Only the **Blue Card** UID can be changed.
In `diagram.json` the reader has:

```json
"attrs": { "uid": "04:A1:B2:C3" }
```

That is the Blue Card's UID (card 1 of the test database). Change it there, save,
and restart the simulation. Format: 4 or 7 bytes, two hex digits each, ":" between them.
The other cards keep fixed UIDs (Green 11:22:33:44, Red AA:BB:CC:DD, ...).
