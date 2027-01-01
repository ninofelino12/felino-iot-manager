# Device telemetry firmware example

This folder contains a generic ESP32 / ESP8266 telemetry sender. It demonstrates a batch containing temperature, humidity, supply voltage, and water level. The values in `readSensorValues()` are demo placeholders, not live sensor readings. Replace them with values from the sensors installed on your board.

## Setup

1. Run database migrations `001` through `005` on Neon.
2. Register the device in Felino IoT Manager and save its one-time heartbeat token.
3. Copy `config.local.example.h` to `config.local.h`.
4. Fill in WiFi credentials, HTTPS API URL, Device Key, token, and trusted root CA.
5. Install ArduinoJson 7.x from Arduino Library Manager.
6. Open `telemetry.ino`, select the board, and upload.

Do not disable TLS validation. Do not commit `config.local.h`, WiFi passwords, or device tokens. The API accepts up to 40 readings per request and rejects invalid credentials.
