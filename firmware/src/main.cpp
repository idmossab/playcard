// Panda Land - machine card reader, step E2.
// Connects to Wi-Fi, asks the backend who this reader is (GET /api/device/me),
// and reads cards like in E1 (no tap request to the backend yet).

#include <Arduino.h>
#include <SPI.h>               // the bus the card reader uses
#include <Wire.h>              // the I2C bus the screen uses
#include <MFRC522.h>           // the RC522 card reader
#include <Adafruit_GFX.h>      // drawing text on the screen
#include <Adafruit_SSD1306.h>  // the SSD1306 OLED screen
#include <WiFi.h>              // Wi-Fi
#include <WiFiClientSecure.h>  // https connections
#include <HTTPClient.h>        // HTTP requests (GET, POST)
#include <ArduinoJson.h>       // reading the JSON answers

#include "config.h"            // Wi-Fi name, backend address, device key (copy of config.example.h)

// ---------- Pins (GPIO numbers on the ESP32) ----------

// RC522 card reader (SPI bus)
const int PIN_RFID_SS = 4;     // "SDA" on the RC522 board: chip select
const int PIN_RFID_RST = 27;   // reset
const int PIN_SPI_SCK = 18;    // clock
const int PIN_SPI_MOSI = 23;   // data from the ESP32 to the reader
const int PIN_SPI_MISO = 19;   // data from the reader to the ESP32

// OLED screen (I2C bus)
const int PIN_OLED_SDA = 21;   // data
const int PIN_OLED_SCL = 22;   // clock

// Buzzer and the coin pulse to the machine (the LED stands for it, used in a later step)
const int PIN_BUZZER = 25;
const int PIN_COIN = 26;

// ---------- Settings ----------

const uint8_t OLED_ADDRESS = 0x3C;   // the I2C address of the screen
const int OLED_WIDTH = 128;          // pixels
const int OLED_HEIGHT = 64;

const unsigned long SHOW_CARD_MS = 2000;       // how long the UID stays on the screen
const unsigned long SAME_CARD_PAUSE_MS = 2000; // the same card is ignored for this long
const unsigned int BEEP_HZ = 2000;             // beep pitch
const unsigned long BEEP_MS = 100;             // beep length

const unsigned long WIFI_WAIT_MS = 15000;      // how long to wait for Wi-Fi at start
const unsigned long CHECK_EVERY_MS = 10000;    // ask the backend again every 10 seconds
const int HTTP_TIMEOUT_MS = 5000;              // give up on an answer after 5 seconds

// ---------- The state of the reader ----------

// Status says if the reader can work. The screen shows it when no card is on it.
enum Status {
  NO_WIFI,         // not connected to Wi-Fi
  OUT_OF_SERVICE,  // Wi-Fi OK, but no good answer from the backend
  BAD_KEY,         // the backend does not know DEVICE_KEY (or the device is switched off)
  READY            // the backend knows us: cards can be used
};

// ---------- The parts and what the program remembers ----------

MFRC522 cardReader(PIN_RFID_SS, PIN_RFID_RST);
Adafruit_SSD1306 screen(OLED_WIDTH, OLED_HEIGHT, &Wire, -1);  // -1: the screen has no reset pin

Status status = NO_WIFI;
String deviceName = "";           // from the backend, e.g. "machine-1"
unsigned long lastCheckAt = 0;    // when we last asked the backend (millis)

String lastUid = "";              // the last card we read
unsigned long lastReadAt = 0;     // when we read it (millis)
bool showingCard = false;         // true while a UID is on the screen

// ---------- Screen ----------

// showScreen clears the screen and writes a small title and a bigger message under it.
void showScreen(const String &title, const String &message, int messageSize) {
  screen.clearDisplay();
  screen.setTextColor(SSD1306_WHITE);

  screen.setTextSize(1);       // size 1 = 6x8 pixels per letter
  screen.setCursor(0, 0);
  screen.println(title);

  screen.setTextSize(messageSize);
  screen.setCursor(0, 24);
  screen.println(message);

  screen.display();            // nothing appears until display() is called
}

// showStatus shows what the reader is waiting for, from the current status.
void showStatus() {
  if (status == READY) {
    showScreen(deviceName, "Tap your card", 2);
  } else if (status == BAD_KEY) {
    showScreen("Panda Land", "Bad key", 2);
  } else if (status == OUT_OF_SERVICE) {
    showScreen("Panda Land", "Out of service", 2);
  } else {
    showScreen("Panda Land", "No Wi-Fi", 2);
  }
}

// ---------- Wi-Fi ----------

// connectWiFi starts the Wi-Fi and waits up to 15 seconds for it, showing "Wi-Fi..." meanwhile.
// It returns true when connected. If not, the ESP32 keeps trying by itself in the background.
bool connectWiFi() {
  showScreen("Panda Land", "Wi-Fi...", 2);
  WiFi.mode(WIFI_STA);                     // STA = a normal Wi-Fi client, like a phone
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD, WIFI_CHANNEL);

  unsigned long startedAt = millis();
  while (WiFi.status() != WL_CONNECTED && millis() - startedAt < WIFI_WAIT_MS) {
    delay(250);                            // waiting here is fine: nothing else to do at start
  }
  return WiFi.status() == WL_CONNECTED;
}

// ---------- Backend ----------

// readDeviceName reads {"ok":true,"name":"machine-1",...} and keeps the name.
// It returns false if the text is not JSON.
bool readDeviceName(const String &body) {
  JsonDocument doc;
  DeserializationError error = deserializeJson(doc, body);
  if (error) {
    Serial.printf("Bad JSON: %s\n", error.c_str());
    return false;
  }
  deviceName = doc["name"] | "?";          // "?" if the answer has no "name"
  return true;
}

// askWhoAmI calls GET /api/device/me with our key, and returns the new status.
// On 200 it also saves the device name from the JSON answer.
Status askWhoAmI() {
  // WiFiClientSecure does the https part (encryption).
  // FOR TESTS ONLY: setInsecure() accepts any server certificate, so a fake server
  // could pretend to be ours. Fine for a temporary test tunnel, never for the real hall.
  WiFiClientSecure secureClient;
  secureClient.setInsecure();

  HTTPClient http;
  http.setConnectTimeout(HTTP_TIMEOUT_MS);
  http.setTimeout(HTTP_TIMEOUT_MS);
  String url = String(API_BASE_URL) + "/api/device/me";
  if (!http.begin(secureClient, url)) {
    return OUT_OF_SERVICE;                 // the address in config.h is not a valid URL
  }
  http.addHeader("X-Device-Key", DEVICE_KEY);

  int code = http.GET();                   // sends the request and waits for the answer
  Status result = OUT_OF_SERVICE;          // no answer (code < 0), or any other code
  if (code == 200) {
    result = readDeviceName(http.getString()) ? READY : OUT_OF_SERVICE;
  } else if (code == 401) {
    result = BAD_KEY;
  }
  Serial.printf("GET /api/device/me -> %d\n", code);

  http.end();                              // close the connection
  return result;
}

// checkConnection finds the new status: no Wi-Fi, or the backend's answer.
// It redraws the screen, unless a card UID is on it (that screen ends by itself).
void checkConnection() {
  if (WiFi.status() != WL_CONNECTED) {
    status = NO_WIFI;
    WiFi.reconnect();                      // try again
  } else {
    status = askWhoAmI();
  }
  lastCheckAt = millis();
  if (!showingCard) {
    showStatus();
  }
}

// ---------- Card reader (as in E1) ----------

// uidToText turns the UID bytes into text like "04:A1:B2:C3":
// two uppercase hex digits per byte, ":" between the bytes.
String uidToText(const byte *bytes, byte size) {
  String text = "";
  for (byte i = 0; i < size; i++) {
    if (i > 0) {
      text += ":";
    }
    char twoDigits[3];                        // 2 letters + the end-of-text mark
    snprintf(twoDigits, sizeof(twoDigits), "%02X", bytes[i]);  // %02X: hex, uppercase, 2 digits
    text += twoDigits;
  }
  return text;
}

// readCard returns the UID text of a card that was just tapped, or "" if there is none.
String readCard() {
  if (!cardReader.PICC_IsNewCardPresent()) {   // is a card near the reader?
    return "";
  }
  if (!cardReader.PICC_ReadCardSerial()) {     // read its UID
    return "";
  }
  String uid = uidToText(cardReader.uid.uidByte, cardReader.uid.size);
  cardReader.PICC_HaltA();                     // tell the card we are done with it
  return uid;
}

// isRepeat says if this is the same card as last time, less than 2 seconds ago.
bool isRepeat(const String &uid) {
  return uid == lastUid && millis() - lastReadAt < SAME_CARD_PAUSE_MS;
}

// ---------- Buzzer ----------

// beep plays a short sound. tone() returns at once; the sound stops by itself.
void beep() {
  tone(PIN_BUZZER, BEEP_HZ, BEEP_MS);
}

// ---------- Start and main loop ----------

// setup runs once when the ESP32 starts.
void setup() {
  Serial.begin(115200);

  pinMode(PIN_COIN, OUTPUT);
  digitalWrite(PIN_COIN, LOW);   // no coin pulse yet

  // The screen: start I2C on our two pins, then the screen itself.
  Wire.begin(PIN_OLED_SDA, PIN_OLED_SCL);
  if (!screen.begin(SSD1306_SWITCHCAPVCC, OLED_ADDRESS)) {
    Serial.println("Screen not found: check the OLED wiring");
  }

  // The card reader: start SPI on our pins, then the reader.
  SPI.begin(PIN_SPI_SCK, PIN_SPI_MISO, PIN_SPI_MOSI, PIN_RFID_SS);
  cardReader.PCD_Init();

  showScreen("", "Panda Land", 2);
  delay(1500);                   // a short welcome, only once at start

  if (connectWiFi()) {
    showScreen("Panda Land", "Wi-Fi OK", 2);
    Serial.print("Wi-Fi OK, IP ");
    Serial.println(WiFi.localIP());
    delay(1000);
  }
  checkConnection();             // asks the backend (or shows "No Wi-Fi")
}

// loop runs again and again, forever.
void loop() {
  // Every 10 seconds: check Wi-Fi and the backend again.
  if (millis() - lastCheckAt >= CHECK_EVERY_MS) {
    checkConnection();
  }

  // After 2 seconds, the UID screen goes back to the status screen.
  if (showingCard && millis() - lastReadAt >= SHOW_CARD_MS) {
    showingCard = false;
    showStatus();
  }

  String uid = readCard();
  if (uid == "" || isRepeat(uid)) {
    return;                      // no card, or the same card again too soon
  }

  lastUid = uid;
  lastReadAt = millis();
  showingCard = true;

  Serial.println(uid);
  showScreen("Card", uid, 1);    // size 1: even a 7-byte UID fits on one line
  beep();
}
