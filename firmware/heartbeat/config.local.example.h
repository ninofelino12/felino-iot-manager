// Copy this file to config.local.h and fill in the values.
// NEVER commit config.local.h. It contains WiFi credentials and the device token.
#pragma once

#define WIFI_SSID "YOUR_WIFI_NAME"
#define WIFI_PASSWORD "YOUR_WIFI_PASSWORD"

// Full HTTPS endpoint, including /api/v1/devices/heartbeat
#define HEARTBEAT_URL "https://YOUR_API_DOMAIN/api/v1/devices/heartbeat"

#define DEVICE_KEY "water-node-001"
#define HEARTBEAT_TOKEN "PASTE_ONE_TIME_TOKEN_HERE"
#define FIRMWARE_VERSION "1.0.0"

// PEM root/intermediate CA certificate for your API host.
// Obtain the correct CA chain from your hosting provider / certificate issuer.
// Keep the PEM markers and line breaks. Do not use an empty certificate.
static const char ROOT_CA[] PROGMEM = R"EOF(
-----BEGIN CERTIFICATE-----
PASTE_THE_CA_CERTIFICATE_HERE
-----END CERTIFICATE-----
)EOF";
