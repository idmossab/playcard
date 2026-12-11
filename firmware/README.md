# Panda Land - card reader firmware

ESP32 DevKit + RC522 card reader + SSD1306 OLED + buzzer (+ a relay for the cinema door).
Step E4: one program for two devices, chosen by `DEVICE_MODE` in `src/config.h`:

- **machine**: each tap sends `POST /api/machine/tap`; if paid, the coin pulse on GPIO26.
- **cinema door**: each tap sends `POST /api/cinema/tap`; if paid, the door lock relay on GPIO32
  is ON for 5 seconds.

## Files

| File | What it is |
|---|---|
| `platformio.ini` | the PlatformIO project: board `esp32dev`, Arduino, the 4 libraries |
| `src/main.cpp` | the program |
| `src/config.example.h` | the settings to copy into `src/config.h` |
| `src/config.h` | this reader's settings: Wi-Fi, backend address, device key. **Not in git** |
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
| Relay module ("door lock"; ON when IN is LOW) | IN | 32 |
| Relay module | VCC / GND | 5V / GND |
| Red LED + 220 Ω on the relay's NO contact (COM to 3V3) | | |

## Settings: `src/config.h`

The first time, copy the example (the build fails without `config.h`):

```bash
cp src/config.example.h src/config.h
```

Then set `WIFI_SSID`, `WIFI_PASSWORD`, `WIFI_CHANNEL`, `API_BASE_URL`, `DEVICE_MODE` and
`DEVICE_KEY` in `src/config.h`. After any change: build again.

An older `config.h` (from E3) has no `DEVICE_MODE`: the build stops with a message. Copy the
`DEVICE_MODE` lines from `config.example.h`.

### Switch between machine and cinema door

| Device | In `src/config.h` |
|---|---|
| machine | `#define DEVICE_MODE MODE_MACHINE` and `#define DEVICE_KEY "dev-machine-1"` |
| cinema door | `#define DEVICE_MODE MODE_CINEMA_DOOR` and `#define DEVICE_KEY "dev-cinema-door"` |

The key must belong to a device of the same kind in the admin page (Devices), else the backend
answers 403 ("Error 403"). Build again after the change.

## Reach the local backend from Wokwi (Cloudflare quick tunnel)

Wokwi's free Wi-Fi ("Wokwi-GUEST") reaches the internet, but not `localhost` on your PC.
A Cloudflare *quick tunnel* gives your local backend a temporary public https address.

1. Install `cloudflared` once (Arch: `sudo pacman -S cloudflared`; others: see
   https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/).
2. Start the backend: `cd backend && go run .`
3. In another terminal, start the tunnel:

   ```bash
   cloudflared tunnel --url http://localhost:8000
   ```

   It prints an address like `https://some-random-words.trycloudflare.com`.
4. Put it in `src/config.h`, with no `/` at the end:

   ```c
   #define API_BASE_URL "https://some-random-words.trycloudflare.com"
   ```

5. Build, then start Wokwi (below).
6. **When you are done testing, stop the tunnel** (Ctrl+C in its terminal). While it runs,
   anyone who knows the address can reach your backend. A new tunnel gets a new address:
   update `config.h` each time.

The test uses `setInsecure()` (no check of the server's certificate). This is only acceptable
for this temporary test; see the comment in `askWhoAmI()` in `main.cpp`.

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
4. The screen shows "Panda Land", "Wi-Fi...", "Wi-Fi OK", then the device name (e.g. `machine-1`)
   and "Tap your card".
5. Click the **RC522** reader in the circuit, choose a card, and press **Tap** (it shows the card
   for half a second, like a real tap) or use the **Hold** switch (the card stays on the reader:
   it is charged once only). The Serial monitor (bottom of the Wokwi tab) shows each request and
   its answer code.

What the screen shows when no card is on it:

| Screen | Meaning |
|---|---|
| device name + "Tap your card" | the backend answered 200: ready |
| "Bad key" | 401: `DEVICE_KEY` is wrong, or the device is switched off in the admin page |
| "Out of service" | no answer, or another error (for example the tunnel runs but the backend is stopped) |
| "No Wi-Fi" | not connected; it keeps trying |

The reader checks its key again every 30 seconds (only when no card was read in the last 5 s),
so it comes back by itself within about 30 seconds.

## A tap

1. The card is read. **The same card counts again only after it was removed from the reader**
   (no card seen for 1 second) **and** 5 seconds passed since its result. So a card left on the
   reader pays once only. A different card is read at once.
2. Only when the reader is ready: `POST /api/machine/tap` (or `/api/cinema/tap`) with
   `{"card_uid":"04:A1:B2:C3","request_id":"machine-1-482913057"}`.
   The `request_id` is `<device name>-<counter>`. The counter is saved in flash (Preferences)
   before each tap, so it is never reused, even after a power cut.
3. No answer within 3 seconds: sent once more with the **same** `request_id`, so the backend
   can not charge twice. Still nothing: "Out of service".
4. The result stays 3 seconds. Machine:

| Answer | Screen | Sound | Coin pulse |
|---|---|---|---|
| 200 | "OK!" + "Balance: N" | one short beep | yes: GPIO26 HIGH for 100 ms (the LED blinks) |
| 402 | "Not enough points" + "Balance: N" | two low beeps | no |
| 403 `card_blocked` | "Card blocked" | two low beeps | no |
| 404 | "Unknown card" | two low beeps | no |
| 401 | "Bad key" | two low beeps | no |
| no answer | "Out of service" | two low beeps | no |
| other | "Error N" | two low beeps | no |

Cinema door: the same, except:

| Answer | Screen | Sound | Door |
|---|---|---|---|
| 200 | "Welcome!" + "N persons" | one short beep | relay ON for 5 s (the red LED is on), then OFF |
| 409 `hall_closed` | "Hall closed" | two low beeps | stays closed |
| 409 `after_closing` | "Too late today" | two low beeps | stays closed |

The relay is switched OFF first thing at every start, and the relay board is OFF while the ESP32
restarts (its IN pin is then not driven).

**Wokwi starts with empty flash at each run**, so the saved counter is lost when the simulation
restarts. A counter that was never saved starts at a random number (not 0), so a restarted
simulation (or a new ESP32 with the same key) does not reuse old `request_id`s.

## Choose the card UID

Click the RC522: the panel has 6 cards. Only the **Blue Card** UID can be changed.
In `diagram.json` the reader has:

```json
"attrs": { "uid": "04:A1:B2:C3" }
```

That is the Blue Card's UID (card 1 of the test database). Change it there, save,
and restart the simulation. Format: 4 or 7 bytes, two hex digits each, ":" between them.
The other cards keep fixed UIDs (Green 11:22:33:44, Red AA:BB:CC:DD, ...).
