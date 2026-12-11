// Settings for one reader. Copy this file to config.h and fill it in:
//   cp src/config.example.h src/config.h
// config.h is NOT saved in git (it holds the device key).

#pragma once  // read this file only once, even if it is included twice

// Wi-Fi. In Wokwi the network is "Wokwi-GUEST", with no password.
#define WIFI_SSID "Wokwi-GUEST"
#define WIFI_PASSWORD ""
// Wi-Fi channel: 6 in Wokwi (skips a 4-second search). 0 = search all channels (a real Wi-Fi).
#define WIFI_CHANNEL 6

// The backend, with no "/" at the end. http:// and https:// both work.
// In Wokwi: the https://....trycloudflare.com address printed by cloudflared (see README.md).
// In the hall: the PC on the local Wi-Fi, e.g. "http://192.168.1.10:8000".
#define API_BASE_URL "https://your-tunnel.trycloudflare.com"

// What this reader does: MODE_MACHINE (coin pulse) or MODE_CINEMA_DOOR (door lock).
#define DEVICE_MODE MODE_MACHINE

// This reader's key, from the admin page (Devices). It must be a device of the same kind:
// test data: "dev-machine-1" (machine-1) or "dev-cinema-door" (cinema-door).
#define DEVICE_KEY "dev-machine-1"
