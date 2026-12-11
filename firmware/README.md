# Panda Land - machine reader firmware

ESP32 DevKit + RC522 card reader + SSD1306 OLED + buzzer.
Step E2: Wi-Fi, then `GET /api/device/me` to check the device key; cards are read and shown
(no tap request to the backend yet).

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

## Settings: `src/config.h`

The first time, copy the example (the build fails without `config.h`):

```bash
cp src/config.example.h src/config.h
```

Then set `WIFI_SSID`, `WIFI_PASSWORD`, `WIFI_CHANNEL`, `API_BASE_URL` and `DEVICE_KEY` in `src/config.h`.
After any change: build again.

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
5. Click the **RC522** reader in the circuit and pick a card: it is "tapped".
   The UID appears on the screen and in the Serial monitor (bottom of the Wokwi tab), with one beep.

What the screen shows when no card is on it:

| Screen | Meaning |
|---|---|
| device name + "Tap your card" | the backend answered 200: ready |
| "Bad key" | 401: `DEVICE_KEY` is wrong, or the device is switched off in the admin page |
| "Out of service" | no answer, or another error (for example the tunnel runs but the backend is stopped) |
| "No Wi-Fi" | not connected; it keeps trying |

The reader asks the backend again every 10 seconds, so it comes back by itself.

## Choose the card UID

Click the RC522: the panel has 6 cards. Only the **Blue Card** UID can be changed.
In `diagram.json` the reader has:

```json
"attrs": { "uid": "04:A1:B2:C3" }
```

That is the Blue Card's UID (card 1 of the test database). Change it there, save,
and restart the simulation. Format: 4 or 7 bytes, two hex digits each, ":" between them.
The other cards keep fixed UIDs (Green 11:22:33:44, Red AA:BB:CC:DD, ...).
