// Panda Land - machine card reader, step E1.
// Reads an NFC card, shows its UID on the screen and on Serial, and beeps.
// No Wi-Fi yet.

#include <Arduino.h>
#include <SPI.h>               // the bus the card reader uses
#include <Wire.h>              // the I2C bus the screen uses
#include <MFRC522.h>           // the RC522 card reader
#include <Adafruit_GFX.h>      // drawing text on the screen
#include <Adafruit_SSD1306.h>  // the SSD1306 OLED screen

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

// ---------- The parts and what the program remembers ----------

MFRC522 cardReader(PIN_RFID_SS, PIN_RFID_RST);
Adafruit_SSD1306 screen(OLED_WIDTH, OLED_HEIGHT, &Wire, -1);  // -1: the screen has no reset pin

String lastUid = "";              // the last card we read
unsigned long lastReadAt = 0;     // when we read it (millis)
bool showingCard = false;         // true while a UID is on the screen

// ---------- Screen ----------

// showScreen clears the screen and writes a small title and a bigger message under it.
void showScreen(const char *title, const String &message, int messageSize) {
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

// showIdle is the waiting screen.
void showIdle() {
  showScreen("Panda Land", "Tap your card", 2);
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
  showIdle();
  Serial.println("Ready. Tap your card.");
}

// loop runs again and again, forever.
// It never waits with delay(), so a card is noticed at once.
void loop() {
  // After 2 seconds, the UID screen goes back to "Tap your card".
  if (showingCard && millis() - lastReadAt >= SHOW_CARD_MS) {
    showIdle();
    showingCard = false;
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
