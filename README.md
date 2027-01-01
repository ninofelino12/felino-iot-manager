# Felino IoT Project Manager

Central inventory and documentation manager for ESP32 / ESP8266 IoT projects.

## Stack
- Frontend: React + Vite + TypeScript
- Backend: Go + Gin REST API
- Master database: Neon PostgreSQL
- Sensor telemetry: Neon PostgreSQL time-series table (Firebase RTDB bridge planned)
- Source repositories: GitHub

## Structure
- `frontend/`: React dashboard
- `backend/`: Go API
- `database/`: SQL migrations
- `docs/`: product and setup documentation
- `firmware/heartbeat/`: ESP32 / ESP8266 heartbeat example
- `firmware/telemetry/`: generic sensor telemetry example

## Local development
1. Run SQL migrations `001_init.sql` through `005_device_telemetry.sql` on Neon, in order.
2. Copy `backend/.env.example` to `backend/.env` and set `DATABASE_URL`.
3. In `backend/`, run `go mod tidy && go run ./cmd/api`.
4. In `frontend/`, run `npm install`, copy `.env.example` to `.env`, then `npm run dev`.

## Device Inventory

Device Inventory includes project-linked registration, search and filters, device profiles, hardware and firmware metadata, status management, retirement/archive, camera and gallery photo uploads, photo deletion, and an OpenRouter-powered device assistant.

## ESP32 / ESP8266 heartbeat

Register a device in the dashboard and securely save the one-time heartbeat token. Firmware examples are in `firmware/heartbeat/`. The sketch sends a heartbeat every 60 seconds over validated HTTPS. Backend marks devices offline after the configured timeout (default 180 seconds).

See [heartbeat firmware](firmware/heartbeat/README.md), [telemetry firmware](firmware/telemetry/README.md), and [local setup](docs/setup.md). Never commit local firmware config files, WiFi credentials, or device tokens.

## Device telemetry

The telemetry endpoint accepts up to 40 named numeric readings in one authenticated batch. Latest values and per-metric history are available in Device Detail. The generic firmware example shows temperature, humidity, voltage, and water level placeholders; replace them with actual sensor readings.
