// Panda Land - card reader, step E4. One program for two devices (DEVICE_MODE in config.h):
// - MODE_MACHINE: each tap pays one game (POST /api/machine/tap); if paid, the coin pulse.
// - MODE_CINEMA_DOOR: each tap pays the cinema (POST /api/cinema/tap); if paid, the door opens.
// Both connect to Wi-Fi and check their key with the backend first.

#include <Arduino.h>
#include <SPI.h>               // the bus the card reader uses
#include <Wire.h>              // the I2C bus the screen uses
#include <MFRC522.h>           // the RC522 card reader
#include <Adafruit_GFX.h>      // drawing text on the screen
#include <Adafruit_SSD1306.h>  // the SSD1306 OLED screen
#include <WiFi.h>              // Wi-Fi, and WiFiClient for http://
#include <WiFiClientSecure.h>  // https://
#include <HTTPClient.h>        // HTTP requests (GET, POST)
#include <ArduinoJson.h>       // reading and writing JSON
#include <Preferences.h>       // small values saved in flash (NVS), kept after a power cut

// The two kinds of device. config.h chooses one with DEVICE_MODE.
#define MODE_MACHINE 1
#define MODE_CINEMA_DOOR 2

#include "config.h"            // Wi-Fi name, backend address, device key, mode (copy of config.example.h)

#ifndef DEVICE_MODE
#error "config.h has no DEVICE_MODE: copy the new lines from config.example.h"
#endif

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

// Buzzer, and the coin pulse to the machine (an LED in Wokwi)
const int PIN_BUZZER = 25;
const int PIN_COIN = 26;

// The door lock relay (cinema door only). Like most relay boards, it is ON when its IN pin is LOW,
// and OFF when IN is HIGH or not connected (so it stays OFF while the ESP32 restarts).
const int PIN_DOOR_RELAY = 32;
const int RELAY_ON = LOW;
const int RELAY_OFF = HIGH;

// ---------- Settings ----------

const uint8_t OLED_ADDRESS = 0x3C;   // the I2C address of the screen
const int OLED_WIDTH = 128;          // pixels
const int OLED_HEIGHT = 64;

const unsigned long SHOW_RESULT_MS = 3000;     // how long a tap result stays on the screen
const unsigned long SAME_CARD_PAUSE_MS = 5000; // the same card is ignored for this long: one tap = one game
const unsigned long PULSE_MS = 100;            // length of the coin pulse
const unsigned long DOOR_OPEN_MS = 5000;       // how long the door stays unlocked
const unsigned long REMOVED_AFTER_MS = 1000;   // no card seen for this long = the card was removed

const unsigned long WIFI_WAIT_MS = 15000;      // how long to wait for Wi-Fi at start
const unsigned long CHECK_EVERY_MS = 30000;    // check the key with the backend every 30 seconds...
const unsigned long QUIET_BEFORE_CHECK_MS = 5000; // ...but only if no card was read in the last 5 seconds
const int HTTP_TIMEOUT_MS = 3000;              // give up on an answer after 3 seconds

const char *PREFS_SPACE = "panda";             // our folder in the saved settings (NVS)
const char *COUNTER_KEY = "tapCounter";        // the name of the saved tap counter

// ---------- The state of the reader ----------

// Status says if the reader can work. The screen shows it when no result is on it.
enum Status {
  NO_WIFI,         // not connected to Wi-Fi
  OUT_OF_SERVICE,  // Wi-Fi OK, but no good answer from the backend
  BAD_KEY,         // the backend does not know DEVICE_KEY (or the device is switched off)
  READY            // the backend knows us: taps can be sent
};

// TapAnswer is what the backend said about one tap.
struct TapAnswer {
  int code;        // HTTP status: 200, 402... or below 0 when there was no answer
  long balance;    // "balance" from the JSON (200 and 402)
  long persons;    // "persons" from the JSON (cinema door, 200)
  String error;    // "error" from the JSON, e.g. "card_blocked"
};

// ---------- The parts and what the program remembers ----------

MFRC522 cardReader(PIN_RFID_SS, PIN_RFID_RST);
Adafruit_SSD1306 screen(OLED_WIDTH, OLED_HEIGHT, &Wire, -1);  // -1: the screen has no reset pin
Preferences prefs;
WiFiClient plainClient;           // used for http:// addresses
WiFiClientSecure secureClient;    // used for https:// addresses

Status status = NO_WIFI;
String deviceName = "";           // from the backend, e.g. "machine-1"
unsigned long lastCheckAt = 0;    // when we last asked the backend (millis)

String lastUid = "";              // the last card we read
unsigned long lastReadAt = 0;     // when we finished with it (millis)
unsigned long lastSeenAt = 0;     // when the reader last saw that card (millis)
bool cardRemoved = true;          // true once that card was away from the reader for 1 second
bool showingResult = false;       // true while a tap result is on the screen

bool doorOpen = false;            // true while the door relay is ON
unsigned long doorOpenedAt = 0;   // when it was switched ON (millis)

// ---------- Screen ----------

// showScreen clears the screen and writes a small title, a bigger message, and a small footer.
// A "\n" in the message starts a new line (size 2 fits about 10 letters per line).
void showScreen(const String &title, const String &message, int messageSize, const String &footer = "") {
  screen.clearDisplay();
  screen.setTextColor(SSD1306_WHITE);

  screen.setTextSize(1);       // size 1 = 6x8 pixels per letter
  screen.setCursor(0, 0);
  screen.println(title);

  screen.setTextSize(messageSize);
  screen.setCursor(0, 16);
  screen.println(message);

  screen.setTextSize(1);
  screen.setCursor(0, 54);     // the last line of the screen
  screen.println(footer);

  screen.display();            // nothing appears until display() is called
}

// showStatus shows what the reader is waiting for, from the current status.
void showStatus() {
  if (status == READY) {
    showScreen(deviceName, "Tap your\ncard", 2);
  } else if (status == BAD_KEY) {
    showScreen("Panda Land", "Bad key", 2);
  } else if (status == OUT_OF_SERVICE) {
    showScreen("Panda Land", "Out of\nservice", 2);
  } else {
    showScreen("Panda Land", "No Wi-Fi", 2);
  }
}

// ---------- Sounds and the coin pulse ----------

// okBeep: one short high beep. tone() returns at once; the sound stops by itself.
void okBeep() {
  tone(PIN_BUZZER, 2000, 100);
}

// errorBeeps: two low beeps. Here we wait between them, so the two can be heard.
void errorBeeps() {
  tone(PIN_BUZZER, 400, 150);
  delay(250);
  tone(PIN_BUZZER, 400, 150);
}

// coinPulse tells the machine "a coin was inserted": the pin is HIGH for 100 ms, then LOW.
void coinPulse() {
  digitalWrite(PIN_COIN, HIGH);
  delay(PULSE_MS);
  digitalWrite(PIN_COIN, LOW);
}

// ---------- The door relay (cinema door) ----------

// openDoor switches the relay ON. closeDoorWhenTime() switches it OFF 5 seconds later,
// so the reader keeps working while the door is open.
void openDoor() {
  digitalWrite(PIN_DOOR_RELAY, RELAY_ON);
  doorOpen = true;
  doorOpenedAt = millis();
}

// closeDoorWhenTime switches the relay OFF when the door was open for DOOR_OPEN_MS.
void closeDoorWhenTime() {
  if (doorOpen && millis() - doorOpenedAt >= DOOR_OPEN_MS) {
    digitalWrite(PIN_DOOR_RELAY, RELAY_OFF);
    doorOpen = false;
  }
}

// ---------- Wi-Fi ----------

// connectWiFi starts the Wi-Fi and waits up to 15 seconds for it, showing "Wi-Fi..." meanwhile.
// It returns true when connected. If not, checkConnection() keeps trying later.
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

// ---------- HTTP ----------

// beginRequest prepares a request to API_BASE_URL + path, with a 3-second timeout.
// http:// uses a plain WiFiClient (the hall's local Wi-Fi), https:// uses WiFiClientSecure.
bool beginRequest(HTTPClient &http, const String &path) {
  String url = String(API_BASE_URL) + path;
  http.setConnectTimeout(HTTP_TIMEOUT_MS);
  http.setTimeout(HTTP_TIMEOUT_MS);

  if (url.startsWith("https://")) {
    // FOR TESTS ONLY: setInsecure() accepts any server certificate, so a fake server
    // could pretend to be ours. Fine for a temporary test tunnel, never for the real hall.
    secureClient.setInsecure();
    secureClient.setHandshakeTimeout(HTTP_TIMEOUT_MS / 1000);   // in seconds
    return http.begin(secureClient, url);
  }
  return http.begin(plainClient, url);
}

// ---------- Backend: who am I? ----------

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
Status askWhoAmI() {
  HTTPClient http;
  if (!beginRequest(http, "/api/device/me")) {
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
// It redraws the screen, unless a tap result is on it (that screen ends by itself).
void checkConnection() {
  if (WiFi.status() != WL_CONNECTED) {
    status = NO_WIFI;
    WiFi.reconnect();                      // try again
  } else {
    status = askWhoAmI();
  }
  lastCheckAt = millis();
  if (!showingResult) {
    showStatus();
  }
}

// timeToCheck: 30 seconds since the last check, and no card in the last 5 seconds,
// so the check never makes a child wait.
bool timeToCheck() {
  return millis() - lastCheckAt >= CHECK_EVERY_MS && millis() - lastReadAt >= QUIET_BEFORE_CHECK_MS;
}

// ---------- The request_id counter ----------

// firstCounter is used once, when no counter was ever saved (a new ESP32, or erased flash).
// It starts at a random number instead of 0: if this reader's flash was erased, its old
// request_ids are still in the backend, and starting again at 0 would reuse them.
// The backend answers a reused request_id with "OK" without charging: a free game.
unsigned long firstCounter() {
  return (esp_random() ^ micros()) % 1000000000UL;   // mix two unpredictable numbers, 9 digits max
}

// nextRequestId adds 1 to the saved counter and returns "<device name>-<counter>",
// e.g. "machine-1-000127". The counter is saved BEFORE the tap is sent, so even after
// a power cut the next tap gets a new number.
String nextRequestId() {
  unsigned long counter;
  if (prefs.isKey(COUNTER_KEY)) {
    counter = prefs.getULong(COUNTER_KEY) + 1;
  } else {
    counter = firstCounter();
  }
  prefs.putULong(COUNTER_KEY, counter);

  char requestId[64];
  snprintf(requestId, sizeof(requestId), "%s-%06lu", deviceName.c_str(), counter);  // %06lu: at least 6 digits
  return String(requestId);
}

// ---------- Backend: the tap ----------

// tapBody writes {"card_uid":"04:A1:B2:C3","request_id":"machine-1-000127"}.
String tapBody(const String &uid, const String &requestId) {
  JsonDocument doc;
  doc["card_uid"] = uid;
  doc["request_id"] = requestId;
  String text;
  serializeJson(doc, text);
  return text;
}

// tapPath is the backend address for a tap: the machine one or the cinema door one.
String tapPath() {
  if (DEVICE_MODE == MODE_CINEMA_DOOR) {
    return "/api/cinema/tap";
  }
  return "/api/machine/tap";
}

// postTap sends one tap and reads the answer. code < 0 means there was no answer.
TapAnswer postTap(const String &uid, const String &requestId) {
  TapAnswer answer = {-1, 0, 0, ""};
  HTTPClient http;
  if (!beginRequest(http, tapPath())) {
    return answer;
  }
  http.addHeader("X-Device-Key", DEVICE_KEY);
  http.addHeader("Content-Type", "application/json");

  answer.code = http.POST(tapBody(uid, requestId));
  if (answer.code > 0) {
    JsonDocument doc;
    if (!deserializeJson(doc, http.getString())) {   // no error: read the two fields
      answer.balance = doc["balance"] | 0;
      answer.persons = doc["persons"] | 0;
      answer.error = doc["error"] | "";
    }
  }
  Serial.printf("POST %s %s %s -> %d\n", tapPath().c_str(), uid.c_str(), requestId.c_str(), answer.code);

  http.end();
  return answer;
}

// sendTap sends the tap, and once more with the SAME request_id if there was no answer.
// If the first one did reach the backend, the backend sees the same request_id
// and does not charge the card a second time.
TapAnswer sendTap(const String &uid) {
  String requestId = nextRequestId();
  TapAnswer answer = postTap(uid, requestId);
  if (answer.code < 0) {
    Serial.println("No answer: trying once more");
    answer = postTap(uid, requestId);
  }
  return answer;
}

// showPaid: the answer was 200. The machine gets its coin; the cinema door opens.
void showPaid(const TapAnswer &answer) {
  if (DEVICE_MODE == MODE_CINEMA_DOOR) {
    String persons = String(answer.persons) + (answer.persons == 1 ? " person" : " persons");
    showScreen(deviceName, "Welcome!", 2, persons);
    okBeep();
    openDoor();
  } else {
    showScreen(deviceName, "OK!", 2, "Balance: " + String(answer.balance));
    okBeep();
    coinPulse();
  }
}

// showTapAnswer shows the result and makes the sounds. Only a 200 pays (pulse or door).
void showTapAnswer(const TapAnswer &answer) {
  String balance = "Balance: " + String(answer.balance);

  if (answer.code == 200) {
    showPaid(answer);
  } else if (answer.code == 402) {
    showScreen(deviceName, "Not enough\npoints", 2, balance);
    errorBeeps();
  } else if (answer.code == 403 && answer.error == "card_blocked") {
    showScreen(deviceName, "Card\nblocked", 2);
    errorBeeps();
  } else if (answer.code == 404) {
    showScreen(deviceName, "Unknown\ncard", 2);
    errorBeeps();
  } else if (answer.code == 409 && answer.error == "hall_closed") {   // cinema door only
    showScreen(deviceName, "Hall\nclosed", 2);
    errorBeeps();
  } else if (answer.code == 409 && answer.error == "after_closing") { // cinema door only
    showScreen(deviceName, "Too late\ntoday", 2);
    errorBeeps();
  } else if (answer.code == 401) {
    status = BAD_KEY;
    showScreen("Panda Land", "Bad key", 2);
    errorBeeps();
  } else if (answer.code < 0) {
    showScreen("Panda Land", "Out of\nservice", 2);
    errorBeeps();
  } else {
    showScreen(deviceName, "Error " + String(answer.code), 2);
    errorBeeps();
  }
}

// ---------- Card reader ----------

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

// cardAnswers asks "is any card there?". A card we put to sleep with PICC_HaltA answers
// only the "wake up" call (WUPA), not the normal "request" call (REQA), so we try both.
bool cardAnswers() {
  if (cardReader.PICC_IsNewCardPresent()) {    // REQA: a card that is not asleep
    return true;
  }
  byte answer[2];                              // the card's short reply (ATQA), not used
  byte answerSize = sizeof(answer);
  MFRC522::StatusCode result = cardReader.PICC_WakeupA(answer, &answerSize);  // WUPA: also a sleeping card
  return result == MFRC522::STATUS_OK || result == MFRC522::STATUS_COLLISION;  // COLLISION: 2 cards
}

// readCard returns the UID text of the card on the reader (new or already read), or "" if none.
String readCard() {
  if (!cardAnswers()) {
    return "";
  }
  if (!cardReader.PICC_ReadCardSerial()) {     // read its UID
    return "";
  }
  String uid = uidToText(cardReader.uid.uidByte, cardReader.uid.size);
  cardReader.PICC_HaltA();                     // put the card to sleep: we are done with it
  return uid;
}

// noteRemoved: no card is on the reader now. After 1 second without the last card,
// it counts as removed.
void noteRemoved() {
  if (millis() - lastSeenAt >= REMOVED_AFTER_MS) {
    cardRemoved = true;
  }
}

// isRepeat says if this card must be ignored: the same card as last time that was not
// removed from the reader yet, or that came back less than 5 seconds after its tap.
// A different card is never a repeat.
bool isRepeat(const String &uid) {
  if (uid != lastUid) {
    return false;
  }
  lastSeenAt = millis();                       // the last card is still (or again) on the reader
  return !cardRemoved || millis() - lastReadAt < SAME_CARD_PAUSE_MS;
}

// handleCard: one new card. Sends the tap only when the reader is READY.
void handleCard(const String &uid) {
  Serial.println(uid);
  if (status != READY) {
    showStatus();                // No Wi-Fi / Out of service / Bad key
    errorBeeps();
    return;
  }
  showScreen(deviceName, "Wait...", 2);
  showTapAnswer(sendTap(uid));
}

// ---------- Start and main loop ----------

// setup runs once when the ESP32 starts.
void setup() {
  // The door relay first: OFF at once after any start or reset.
  pinMode(PIN_DOOR_RELAY, OUTPUT);
  digitalWrite(PIN_DOOR_RELAY, RELAY_OFF);

  Serial.begin(115200);

  pinMode(PIN_COIN, OUTPUT);
  digitalWrite(PIN_COIN, LOW);   // no coin pulse

  prefs.begin(PREFS_SPACE, false);   // false = we can write, not only read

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
  if (timeToCheck()) {
    checkConnection();
  }

  closeDoorWhenTime();

  // After 3 seconds, the result screen goes back to the status screen.
  if (showingResult && millis() - lastReadAt >= SHOW_RESULT_MS) {
    showingResult = false;
    showStatus();
  }

  String uid = readCard();
  if (uid == "") {
    noteRemoved();
    return;                      // no card
  }
  if (isRepeat(uid)) {
    return;                      // the same card, not removed yet or too soon
  }

  lastUid = uid;
  handleCard(uid);
  // The 3-second screen and the 5-second pause start when the answer is shown,
  // not when the card was read (the request can take a few seconds).
  lastReadAt = millis();
  lastSeenAt = millis();
  cardRemoved = false;           // this card must leave the reader before it counts again
  showingResult = true;
}
