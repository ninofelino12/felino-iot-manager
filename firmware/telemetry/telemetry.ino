/*
  Felino IoT Manager telemetry example for ESP32 / ESP8266.
  Libraries: ArduinoJson 7.x.
  Configure WiFi, TELEMETRY_URL, DEVICE_KEY, HEARTBEAT_TOKEN and ROOT_CA.
  Replace the example values in readSensorValues() with your actual sensors.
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
  #error "ESP32 and ESP8266 only"
#endif

unsigned long lastSent = 0;
const unsigned long SEND_INTERVAL_MS = 30000;

struct SensorValues {
  float temperatureC;
  float humidityPct;
  float voltageV;
  float waterLevelCm;
};

// Demo values only. Replace with DHT, ADC, ultrasonic, pressure sensor, etc.
SensorValues readSensorValues() {
  SensorValues values;
  values.temperatureC = 27.4;
  values.humidityPct = 68.0;
  values.voltageV = 4.98;
  values.waterLevelCm = 123.5;
  return values;
}

bool sendTelemetry() {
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
  if (!http.begin(client, TELEMETRY_URL)) return false;

  http.addHeader("Content-Type", "application/json");
  JsonDocument payload;
  payload["device_key"] = DEVICE_KEY;
  payload["token"] = HEARTBEAT_TOKEN;

  SensorValues s = readSensorValues();
  JsonArray readings = payload["readings"].to<JsonArray>();

  JsonObject temperature = readings.add<JsonObject>();
  temperature["key"] = "temperature_c";
  temperature["label"] = "Temperature";
  temperature["value"] = s.temperatureC;
  temperature["unit"] = "°C";

  JsonObject humidity = readings.add<JsonObject>();
  humidity["key"] = "humidity_pct";
  humidity["label"] = "Humidity";
  humidity["value"] = s.humidityPct;
  humidity["unit"] = "%";

  JsonObject voltage = readings.add<JsonObject>();
  voltage["key"] = "voltage_v";
  voltage["label"] = "Supply voltage";
  voltage["value"] = s.voltageV;
  voltage["unit"] = "V";

  JsonObject water = readings.add<JsonObject>();
  water["key"] = "water_level_cm";
  water["label"] = "Water level";
  water["value"] = s.waterLevelCm;
  water["unit"] = "cm";

  String body;
  serializeJson(payload, body);
  int status = http.POST(body);
  String response = http.getString();
  http.end();

  Serial.printf("Telemetry HTTP: %d\n", status);
  if (response.length()) Serial.println(response);
  return status == 202;
}

void setup() {
  Serial.begin(115200);
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  Serial.println("Felino telemetry example starting");
}

void loop() {
  if (WiFi.status() != WL_CONNECTED) {
    delay(500);
    return;
  }
  if (lastSent == 0 || millis() - lastSent >= SEND_INTERVAL_MS) {
    lastSent = millis();
    sendTelemetry();
  }
  delay(100);
}
