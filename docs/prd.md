# PRD: Felino IoT Project Manager

**Version:** 1.0.0  
**Status:** Initial Development

## 1. Overview
Felino IoT Project Manager centralizes inventory and documentation for IoT projects based primarily on ESP32 and ESP8266. It records projects, devices, electronic components, firmware versions, GitHub repositories, Firebase RTDB configuration, documentation and maintenance history.

Project registration supports manual entry and GitHub repository import.

## 2. Goals
- Maintain a searchable catalog of IoT projects.
- Track boards, devices, sensors and components per project.
- Link firmware versions and GitHub repositories.
- Document Firebase RTDB paths and data structures without exposing credentials.
- Track device heartbeat and maintenance history.
- Make project information usable from mobile and desktop.

## 3. Technology
| Layer | Technology |
|---|---|
| Frontend | React + Vite + TypeScript |
| Backend | Go + Gin REST API |
| Master data | Neon PostgreSQL |
| Telemetry | Firebase RTDB |
| Source control | GitHub |
| Deployment | Static frontend hosting + Go-capable backend hosting |

The frontend and backend are independently deployable. Firebase RTDB is for telemetry, not the master inventory database.

## 4. Modules

### 4.1 Dashboard
Show total projects, project status counts, device totals when device module is enabled, and recently updated projects. Provide global search and status/category filters.

### 4.2 Project Management
Fields: ID, slug, name, description, category, status, tags, image URL, created_at, updated_at.
Statuses: planning, development, testing, active, maintenance, archived.
Actions: create, list, view, update, archive, search, manual registration and GitHub import.

### 4.3 Device Management
Fields: device ID, project ID, name, board type, chip model, hardware revision, MAC address, firmware version, installation location, status, last_seen.
A project can contain multiple devices. Online status is derived from heartbeat age and a configurable timeout.

### 4.4 Component Inventory
Track component name, manufacturer, category, model, specifications, interface, voltage, quantity, unit and datasheet URL. Link components to projects and optionally individual devices.

### 4.5 Firmware Management
Track firmware version, framework (Arduino, PlatformIO or ESP-IDF), repository, branch, build date and release notes.

### 4.6 GitHub Integration
Support manual repository URL entry and OAuth-based repository import. Store repository metadata and links. Respect private repository permissions. Never store access tokens in plaintext. Treat imported README and source content as untrusted input.

### 4.7 Firebase RTDB Configuration
Record Firebase project identifier, database URL, logical database name, RTDB paths, schema notes and last data received. Credentials and service-account private keys must not be stored in ordinary project records or exposed to the browser.

### 4.8 Documentation
Each project supports Markdown documentation for overview, wiring, pin mapping, architecture, RTDB structure, setup, troubleshooting and maintenance.

### 4.9 Maintenance
Record project/device, date, type, description, action, result and optional next maintenance date.

## 5. Main pages
- Dashboard
- Projects
- Project detail: Overview, Devices, Components, Firmware, Data Sources, GitHub, Documentation, Maintenance
- Devices
- Components
- Repositories
- Settings

## 6. Phase 1 MVP
- Dashboard summary
- Project CRUD
- Project search and status filter
- Responsive navigation and project list
- Neon PostgreSQL migration
- Go Gin REST API
- Basic validation and CORS configuration

## 7. Later phases
- Phase 2: devices and component inventory
- Phase 3: GitHub OAuth/import and firmware tracking
- Phase 4: Firebase RTDB configuration and heartbeat
- Phase 5: Markdown documentation and maintenance logs
- Phase 6: alerts, OTA planning and telemetry visualization

## 8. Acceptance criteria
- A user can create, view, edit and archive projects.
- Projects persist in Neon PostgreSQL.
- Project list supports search and status filtering.
- Frontend communicates only through the Go API.
- API returns consistent JSON errors and uses server-side validation.
- Secrets are provided through environment variables and never committed.
- UI is usable on mobile screens.

## 9. Security
Use HTTPS in deployment, parameterized SQL, explicit CORS origins, server-side secret storage, request validation and rate limiting for public/device-facing endpoints. Add authentication and authorization before exposing private project data publicly.
