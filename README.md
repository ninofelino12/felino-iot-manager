# Felino IoT Project Manager

Central inventory and documentation manager for ESP32 / ESP8266 IoT projects.

## Stack
- Frontend: React + Vite + TypeScript
- Backend: Go + Gin REST API
- Master database: Neon PostgreSQL
- IoT telemetry: Firebase Realtime Database
- Source repositories: GitHub

## Structure
- `frontend/`: React dashboard
- `backend/`: Go API
- `database/`: SQL migrations
- `docs/`: PRD and architecture

## Local development
1. Run `database/001_init.sql` on Neon PostgreSQL.
2. Copy `backend/.env.example` to `backend/.env` and set `DATABASE_URL`.
3. In `backend/`, run `go mod tidy && go run ./cmd/api`.
4. In `frontend/`, run `npm install`, copy `.env.example` to `.env`, then `npm run dev`.

Phase 1 implements project inventory CRUD. Device, component, GitHub, RTDB and maintenance modules are planned next.
