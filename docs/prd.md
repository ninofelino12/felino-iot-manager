# PRD: Felino IoT Project Manager

**Version:** 1.1.0  
**Status:** Active Development  
**Updated:** 2027-01-01

## 1. Product Overview
Felino IoT Project Manager is a responsive workspace for managing IoT projects and their physical devices. It combines project registration, device inventory, technical documentation, firmware/repository references, device connectivity, sensor telemetry, photo records, and AI-assisted technical inspection.

The initial hardware focus is ESP32 and ESP8266, while keeping the data model flexible for other IoT hardware. Project registration is intended to support manual entry and GitHub repository import.

## 2. Goals
1. Keep project and device records in one searchable inventory.
2. Link every device to its parent project.
3. Record hardware identity, firmware, MAC address, installation location, lifecycle status, and photos.
4. Monitor heartbeat and sensor telemetry without treating the inventory database as a real-time telemetry service.
5. Provide contextual AI assistance and photo inspection through OpenRouter.
6. Keep technical documentation and integration metadata close to each project.
7. Support mobile and desktop browsers.

## 3. Users and Use Cases
- IoT developer registering projects, boards, sensors, and firmware.
- Technician inspecting an installed device and recording its condition.
- Maintainer checking online/offline status and recent sensor readings.
- Developer consulting AI about a device using its specifications and photos.

## 4. Technology and Architecture

| Layer | Technology | Responsibility |
|---|---|---|
| Frontend | React + Vite + TypeScript | Responsive UI, camera/gallery, settings and API calls |
| Backend | Go + Gin | Validation, business rules, persistence and integrations |
| Inventory database | Neon PostgreSQL | Projects, devices, photo records and metadata |
| IoT data | Firebase RTDB (planned connector) | Real-time sensor data source where configured |
| AI provider | OpenRouter | Text assistant and image-capable Vision models |
| Source control | GitHub | Firmware/project repository references and planned import |
| Hosting | Vercel frontend + Go-capable API hosting | Independent deployment |

The frontend communicates with the Go API. Neon is the canonical store for project and device inventory. The current backend also provides telemetry ingestion and history endpoints backed by its telemetry repository. Firebase RTDB integration remains planned and must not be represented as active until implemented.

## 5. Product Modules

### 5.1 Dashboard
Show project totals, project status counts, device totals/connectivity summary when available, recently updated projects, and inventory shortcuts.

### 5.2 Project Management
Create, view, update, search, filter, and archive projects. Store category, description, tags, status, image URL, and repository references. Support manual registration; GitHub import is planned.
Statuses: planning, development, testing, active, maintenance, archived.

### 5.3 Device Management
Register multiple devices under a project. Maintain device identity, board/chip information, hardware revision, MAC address, firmware version, installation location, status, and last-seen time. Device detail includes specifications, telemetry, photos, camera/gallery, and contextual AI assistant. See [PRD Devices](./prd-devices.md).

### 5.4 Component Inventory
Track component name, manufacturer, category, model, specifications, interface, voltage, quantity, unit, and datasheet URL. Link components to projects and optionally devices. Full component inventory remains planned.

### 5.5 Firmware and GitHub
Track firmware version, framework (Arduino, PlatformIO, ESP-IDF), repository, branch, build date, and release notes. GitHub OAuth/import and firmware release workflows remain planned beyond basic device firmware metadata.

### 5.6 Connectivity and Telemetry
Authenticate devices through a device key and heartbeat token. Store only a cryptographic token hash. Derive online/offline state from heartbeat age and a configurable timeout. Accept batches of numeric readings and display latest values/history. Firebase RTDB remains a separate planned connector; current HTTP telemetry endpoints do not mean Firebase is already connected.

### 5.7 Device Photos and AI Vision
Support JPEG, PNG, and WebP device photos, browser camera capture, and gallery upload. Users can explicitly select a saved photo for OpenRouter Vision analysis. AI should describe visible components/labels, distinguish observation from uncertainty, and provide a verification checklist. It must not claim electrical safety from a photo alone.

### 5.8 AI Device Assistant
Provide contextual text chat in device detail. Use the selected OpenRouter model and configured key, send device context and limited recent history, and explain that answers require verification.

### 5.9 Documentation
Each project should support Markdown documents for overview, architecture, wiring, pin mapping, RTDB structure, setup, troubleshooting, and maintenance.

### 5.10 Maintenance
Record project/device, date, type, description, action, result, and optional next maintenance date. Full maintenance workflow remains planned.

## 6. Main Pages
- Dashboard
- Projects and Project Detail
- Devices and Device Detail
- Components
- Repositories / GitHub
- Maintenance
- AI Settings

Device Detail currently combines specifications, telemetry, photos/camera, and AI Device Assistant.

## 7. Current Implementation Snapshot

### Present in the repository
- React + Vite + TypeScript frontend and Go + Gin API.
- Neon PostgreSQL-backed project/device records.
- Project CRUD and device CRUD/list/detail/archive APIs.
- Device heartbeat endpoint and offline status monitor.
- Telemetry ingestion, latest-value, and history endpoints.
- Device photo list/create/delete endpoints.
- Device detail UI with specifications, camera capture, gallery upload, photo listing/deletion.
- OpenRouter text-based Device Assistant.
- OpenRouter image-based Device Vision endpoint and per-photo analysis action.
- Browser-local OpenRouter API key/model settings.

### Planned or incomplete
- Firebase RTDB connector and configuration workflow.
- GitHub OAuth and automated repository import.
- Full component inventory and device-component relationships.
- Firmware build/release management.
- Markdown documentation manager.
- Maintenance log module.
- Authentication, authorization, roles, and multi-user access control.
- External object storage for photos and retention policies.
- Automated integration and end-to-end test coverage.

A visible menu or placeholder route is not evidence that the corresponding module is complete.

## 8. Delivery Roadmap

### Phase 1: Project foundation
Dashboard, project CRUD, Neon schema, Go API, responsive shell.

### Phase 2: Device inventory
Device registration/editing, specifications, photo/camera workflow, contextual AI assistant and photo Vision.

### Phase 3: Device connectivity
Heartbeat authentication, online/offline monitoring, telemetry ingestion/latest/history, and Firebase RTDB connector as a separate integration.

### Phase 4: Project engineering records
Components and device-component relationships, firmware records, GitHub repository integration, and Markdown documentation.

### Phase 5: Operations and production readiness
Maintenance history/reminders, authentication/authorization, photo object storage, backups, rate limits, observability, and automated tests.

## 9. Non-Functional Requirements
- Responsive layout for phone and desktop.
- HTTPS for production and camera access.
- API validation, parameterized SQL, explicit CORS allowlist.
- Bounded request bodies and image payloads.
- Clear errors without leaking provider credentials.
- External integrations isolated behind backend services.
- Secrets must never be committed to source control.
- Loading, empty, success, and error states for all major workflows.

## 10. Security and Privacy
- Do not store OpenRouter keys in project/device records.
- Browser localStorage is convenient for a trusted single-user browser, not a secure multi-user secret vault.
- Heartbeat tokens are returned only at device creation; store only a hash in the database.
- Do not store Firebase service-account private keys in ordinary metadata.
- Validate photo format and size server-side.
- Add authentication/authorization before multi-user exposure.
- AI inspection is advisory; electrical and wiring decisions require physical checks and datasheet verification.

## 11. Acceptance Criteria
- Users can create/manage projects and devices.
- Devices belong to valid projects.
- Heartbeat updates last-seen and online state; stale devices become offline.
- Telemetry can be ingested and viewed as latest values/history.
- Users can capture/upload, revisit, and delete device photos.
- Users can request AI analysis for a selected photo with an image-capable model.
- AI results appear in the device assistant and communicate uncertainty.
- Data persists after refresh and the mobile UI remains usable.

## 12. Related Specifications
- [PRD Devices](./prd-devices.md): device inventory, camera, telemetry, heartbeat, and AI requirements.
- [Architecture](./architecture.md): system boundaries and data flow.
- [API Contract](./api.md): HTTP endpoint details.
