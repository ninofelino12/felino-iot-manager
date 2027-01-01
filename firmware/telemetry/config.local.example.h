#pragma once

#define WIFI_SSID "YOUR_WIFI_SSID"
#define WIFI_PASSWORD "YOUR_WIFI_PASSWORD"
#define TELEMETRY_URL "https://YOUR_API_HOST/api/v1/devices/telemetry"
#define DEVICE_KEY "your-device-key"
#define HEARTBEAT_TOKEN "paste-the-one-time-device-token"
#define ROOT_CA R"EOF(
-----BEGIN CERTIFICATE-----
PASTE_YOUR_ROOT_CA_CERTIFICATE_HERE
-----END CERTIFICATE-----
)EOF"
