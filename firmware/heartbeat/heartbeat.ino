/*
  Felino IoT Manager heartbeat example
  Boards: ESP32 and ESP8266
  Libraries: ArduinoJson 7.x (Arduino Library Manager)

  Copy config.local.example.h to config.local.h and fill it in.
  HTTPS certificate validation is enabled. Do not replace it with setInsecure().
*/
#include "config.local.h"
#include <ArduinoJson.h>
#include <HTTPClient.h>

#if defined(ESP8266)
  #include <ESP8266WiFi.h>
  #include <WiFiClientSecureBearSSL.h>
#elif defined(ESP32)
  #include <WiFi.h>
  #include <WiFiClientSecure.h>
#else
  #error "This example supports ESP32 and ESP8266 only."
#endif

static const unsigned long HEARTBEAT_INTERVAL_MS = 60000;
static const unsigned long WIFI_RETRY_INTERVAL_MS = 10000;
static unsigned long lastHeartbeatAt = 0;
static unsigned long lastWiFiAttemptAt = 0;

String macAddress() {
  return WiFi.macAddress();
}

bool connectWiFi() {
  if (WiFi.status() == WL_CONNECTED) return true;

  const unsigned long now = millis();
  if (now - lastWiFiAttemptAt < WIFI_RETRY_INTERVAL_MS) return false;
  lastWiFiAttemptAt = now;

  Serial.printf("Connecting to WiFi: %s\n", WIFI_SSID);
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  return false;
}

bool sendHeartbeat() {
  if (WiFi.status() != WL_CONNECTED) return false;

#if defined(ESP8266)
  BearSSL::WiFiClientSecure client;
  BearSSL::X509List trustedCA(ROOT_CA);
  client.setTrustAnchors(&trustedCA);
#elif defined(ESP32)
  WiFiClientSecure client;
  client.setCACert(ROOT_CA);
#endif

  HTTPClient http;
  http.setConnectTimeout(10000);
  http.setTimeout(10000);

  if (!http.begin(client, HEARTBEAT_URL)) {
    Serial.println("HTTP begin failed");
    return false;
  }

  http.addHeader("Content-Type", "application/json");

  JsonDocument payload;
  payload["device_key"] = DEVICE_KEY;
  payload["token"] = HEARTBEAT_TOKEN;
  payload["firmware_version"] = FIRMWARE_VERSION;
  payload["mac_address"] = macAddress();

  String body;
  serializeJson(payload, body);

  Serial.println("Sending heartbeat...");
  const int statusCode = http.POST(body);
  const String response = http.getString();
  http.end();

  Serial.printf("Heartbeat HTTP status: %d\n", statusCode);
  if (response.length()) Serial.println(response);

  if (statusCode == HTTP_CODE_OK) {
    Serial.println("Heartbeat accepted. Device is online.");
    return true;
  }

  if (statusCode == 401) {
    Serial.println("Authentication failed. Check DEVICE_KEY and HEARTBEAT_TOKEN.");
  } else if (statusCode < 0) {
    Serial.printf("Network/TLS error: %s\n", http.errorToString(statusCode).c_str());
  }
  return false;
}

void setup() {
  Serial.begin(115200);
  delay(200);
  Serial.println();
  Serial.println("Felino IoT heartbeat starting");

  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  lastWiFiAttemptAt = millis();
}

void loop() {
  connectWiFi();

  if (WiFi.status() == WL_CONNECTED) {
    const unsigned long now = millis();
    if (lastHeartbeatAt == 0 || now - lastHeartbeatAt >= HEARTBEAT_INTERVAL_MS) {
      lastHeartbeatAt = now;
      sendHeartbeat();
    }
  } else {
    Serial.println("WiFi disconnected; waiting to reconnect...");
  }

  delay(250);
}
