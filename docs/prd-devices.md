# PRD: Felino IoT Manager - Devices Module

**Version:** 1.0.0  
**Status:** Active Development  
**Updated:** 2027-01-01  
**Parent Product:** [Felino IoT Project Manager](./prd.md)

## 1. Overview
The Devices module manages physical IoT devices registered in a Felino project. A device represents one deployed or development unit, such as an ESP32 board, ESP8266 node, sensor controller, gateway, or other connected hardware.

The module combines device registration/specifications, lifecycle and connectivity, heartbeat authentication, sensor telemetry, photo documentation, and AI-assisted technical inspection through OpenRouter.

## 2. Goals
1. Register and uniquely identify each physical device.
2. Link every device to a parent project.
3. Record hardware, firmware, MAC address, and installation location.
4. Monitor connectivity through authenticated heartbeat.
5. Receive and inspect sensor telemetry.
6. Keep visual records using camera or gallery uploads.
7. Provide contextual AI chat and photo-based Vision analysis.
8. Make the complete workflow usable on mobile browsers.

## 3. Scope

### In scope
- Device list, search, project filter, and status filter.
- Create, view, edit, and archive device.
- Device detail and hardware specifications.
- Heartbeat and online/offline state.
- Telemetry ingest, latest readings, and history chart.
- Photo capture, gallery upload, listing, and deletion.
- OpenRouter text assistant and image-capable Vision analysis.
- Browser-local AI provider/model settings.

### Out of scope
- Project registration and GitHub repository import.
- Component purchasing and stock accounting.
- Firmware build pipelines and OTA deployment.
- Direct Firebase RTDB administration.
- Electrical fault certification based only on a photo.
- Multi-user access control until parent-product authentication is implemented.

## 4. User Stories
- As a developer, I can register an ESP32/ESP8266 device under a project.
- As a technician, I can inspect device identity, hardware, and installation location.
- As a maintainer, I can see whether a device is online and when it last reported.
- As a developer, I can inspect latest sensor values and historical readings.
- As a technician, I can take a photo using the phone camera or choose it from gallery.
- As a maintainer, I can revisit and delete device photos.
- As a developer, I can ask AI questions with device specifications as context.
- As a technician, I can ask AI to inspect a saved photo and identify visible components/labels.
- As a user, I can choose an OpenRouter model and configure the API key in AI Settings.

## 5. Device Data Model

### 5.1 Core fields

| Field | Required | Description |
|---|---:|---|
| id | System | UUID device identifier |
| project_id | Yes | Parent project UUID |
| name | Yes | Human-readable device name |
| device_key | Yes | Unique device key used by firmware/API |
| board_type | Yes | Board family/type, e.g. ESP32 DevKit |
| chip_model | No | MCU/chip model |
| hardware_revision | No | PCB or hardware revision |
| mac_address | No | Network interface MAC address |
| firmware_version | No | Current reported firmware version |
| location | No | Installation location/physical position |
| status | System/User | registered, online, offline, maintenance, retired |
| last_seen | System | Last successful heartbeat/telemetry timestamp |
| created_at | System | Creation timestamp |
| updated_at | System | Last update timestamp |

### 5.2 Relationships
- One project has zero or many devices.
- Each device belongs to exactly one project.
- One device has zero or many photo records.
- One device has zero or many telemetry readings.
- One device can later link to multiple component records.
- Device identity remains stable when descriptive fields change.

## 6. Lifecycle and Status

| Status | Meaning |
|---|---|
| registered | Created but has not yet reported online |
| online | Recent authenticated heartbeat received |
| offline | Heartbeat timeout exceeded |
| maintenance | Temporarily under maintenance |
| retired | Archived/retired and no longer allowed to report |

Rules:
- New devices start as registered unless explicitly set otherwise.
- Valid heartbeat updates last_seen and normally sets status to online.
- A device in maintenance remains in maintenance after heartbeat.
- Background monitor marks stale online devices offline.
- Retired devices cannot heartbeat or ingest telemetry.
- Archiving sets status to retired.

Default offline timeout: 180 seconds, checked every 30 seconds. Configurable using environment variable DEVICE_OFFLINE_AFTER_SECONDS.

## 7. Functional Requirements

### 7.1 Device Inventory
- List devices and show name, key, board, project, status, and last seen.
- Search by device name/key and filter by project/status.
- Create a device with required project, name, device key, and board type.
- Edit descriptive and configuration fields.
- View complete device detail.
- Archive/retire with a confirmation step.
- Display loading, empty, validation, and API error states.
- Reject duplicate device keys.

### 7.2 Device Detail
The detail page contains:
1. Device header and lifecycle status.
2. Hardware specifications.
3. Telemetry cards and history chart.
4. Photo gallery and camera/upload actions.
5. AI Device Assistant conversation.
6. Edit and archive actions.

The page must retain the project relationship and show the project name.

### 7.3 Camera and Photo Management
- Offer live camera preview using browser getUserMedia where supported.
- Prefer the rear-facing camera on mobile devices.
- Request camera permission only after user presses Camera.
- Stop all camera tracks when dialog closes or page unmounts.
- Capture a still image from preview and send it through the photo API.
- Provide Gallery as fallback when camera permission/API is unavailable.
- Resize/compress browser images before upload.
- Display saved photos after upload and page reload.
- Allow users to delete a saved photo.
- Explain permission, HTTPS, unsupported browser, and camera-in-use errors.

Accepted formats: JPEG, PNG, WebP.  
Current photo API maximum decoded image size: 3 MB.  
Current photo listing returns up to 30 most recent photos per device.

Photo metadata:
- id
- device_id
- file_name
- mime_type
- created_at

Photo binary data is currently stored in PostgreSQL. At larger scale, binary objects may move to object storage while metadata retains a stable media reference.

### 7.4 Heartbeat and Device Authentication
- Each registered device receives a high-entropy heartbeat token once at creation.
- The creation response is the only normal response that returns the raw token.
- Backend stores a SHA-256 hash of the token.
- Firmware sends device_key and token to heartbeat endpoint.
- Invalid token, unknown device, or retired device is rejected.
- Successful heartbeat updates last_seen and optional firmware/MAC fields.
- Token must be provisioned securely and must not be committed to a public repository.

Endpoint: POST /api/v1/devices/heartbeat

Example request:
~~~json
{
  "device_key": "water-node-001",
  "token": "DEVICE_HEARTBEAT_TOKEN",
  "firmware_version": "1.0.2",
  "mac_address": "AA:BB:CC:DD:EE:FF"
}
~~~

Success response:
~~~json
{"status":"ok"}
~~~

### 7.5 Telemetry
- Accept batches of numeric readings from authenticated devices.
- Associate each reading with a device and server-side timestamp.
- Display latest value for each metric.
- Allow a metric to be selected to view historical series.
- Refresh latest values periodically in device detail.
- Validate metric keys and limit batch size.
- Reject invalid credentials and retired devices.

Current endpoints:
- POST /api/v1/devices/telemetry
- GET /api/v1/devices/:id/telemetry/latest
- GET /api/v1/devices/:id/telemetry?metric=temperature_c&limit=100

Current ingestion limit: up to 40 numeric readings per request. History limit: 1 to 500 records.

Example:
~~~json
{
  "device_key": "water-node-001",
  "token": "DEVICE_HEARTBEAT_TOKEN",
  "readings": [
    {"key":"temperature_c","label":"Temperature","value":27.4,"unit":"°C"},
    {"key":"humidity_pct","label":"Humidity","value":68,"unit":"%"}
  ]
}
~~~

Firebase RTDB is a planned integration, not implied by these HTTP telemetry endpoints. The API/data adapter should allow a future RTDB source without changing the device UI contract.

### 7.6 AI Device Assistant
- Show AI chat panel in device detail.
- Send current device specifications as context.
- Include bounded recent conversation history.
- Use selected OpenRouter model and configured API key.
- Return assistant text and selected model metadata.
- Provide helpful errors for missing key, provider outage, and invalid model.

Endpoint: POST /api/v1/ai/device-assistant

The key is currently read from browser-local AI Settings and sent to backend per request. Optional backend environment key can be a fallback. This is intended for a trusted single-user environment and must be replaced with protected server-side secret management for multi-user deployment.

### 7.7 AI Photo Vision
- Show Vision action on each saved device photo.
- User explicitly selects which photo to analyze.
- Send image data, device context, question, API key, and selected model to backend.
- Use an image-capable OpenRouter model.
- Ask model to identify visible board/component markings, describe visual condition, and propose an inspection checklist.
- Distinguish visible observations from uncertain interpretation.
- Return analysis in the AI Device Assistant conversation.
- Keep original photo unchanged.

Endpoint: POST /api/v1/ai/device-vision

Supported image types: JPEG, PNG, WebP.  
Current decoded image limit for Vision request: 4 MB.  
Request body is bounded by the API.

AI quality/safety rules:
- Do not invent component identities or ratings when markings are unclear.
- Do not claim wiring, insulation, or a circuit is safe based on an image alone.
- Do not provide definitive diagnosis where image evidence is insufficient.
- Ask for datasheet/measurement verification where relevant.
- AI output is advisory and must be reviewed by a human.

### 7.8 AI Settings
- Mask API key field by default.
- Fetch available model IDs from OpenRouter.
- Allow model selection and manual model ID entry.
- Save key and model in browser localStorage.
- Allow clearing local settings.
- Explain that localStorage is accessible to scripts running in the same origin and is not a secure vault.
- Recommend an image-capable model for Vision; text-only models may reject photo analysis.

## 8. UI and Interaction
- Responsive device list and detail layout.
- Consistent status labels.
- Camera dialog with live preview, capture, close, and gallery fallback.
- Photo thumbnails expose Analyze and Delete actions.
- AI chat distinguishes user and assistant messages.
- Disable duplicate AI requests while one request is running.
- Show progress and actionable errors.
- Do not discard the original photo when provider request fails.

## 9. API Contract Summary

| Method | Endpoint | Purpose |
|---|---|---|
| GET | /api/v1/devices | List/search/filter devices |
| POST | /api/v1/devices | Register device |
| GET | /api/v1/devices/:id | Device detail |
| PUT | /api/v1/devices/:id | Update device |
| POST | /api/v1/devices/:id/archive | Retire device |
| POST | /api/v1/devices/heartbeat | Authenticated heartbeat |
| POST | /api/v1/devices/telemetry | Ingest telemetry |
| GET | /api/v1/devices/:id/telemetry/latest | Latest metrics |
| GET | /api/v1/devices/:id/telemetry | Metric history |
| GET | /api/v1/devices/:id/photos | List photos |
| POST | /api/v1/devices/:id/photos | Save photo |
| DELETE | /api/v1/devices/:id/photos/:photoId | Delete photo |
| POST | /api/v1/ai/device-assistant | Contextual text chat |
| POST | /api/v1/ai/device-vision | Analyze selected photo |

See [API Contract](./api.md) for request/response details.

## 10. Non-Functional Requirements
- Production traffic uses HTTPS.
- Camera permission is user-initiated.
- API validates requests and enforces body/image limits.
- Database access uses parameterized SQL.
- Device credentials are never logged in plaintext.
- API errors do not expose raw secrets/provider credentials.
- AI provider calls have a timeout and bounded response body.
- Device pages remain usable on narrow mobile screens.
- Telemetry history queries are bounded and indexed.
- Photo storage needs retention/backup strategy before large-scale deployment.

## 11. Acceptance Criteria

### Inventory
- User can create, view, edit, search, filter, and retire devices.
- Device is associated with an existing project.
- Duplicate device keys are rejected.
- Specifications persist after refresh.

### Connectivity and telemetry
- Valid heartbeat updates last_seen.
- Invalid credentials and retired devices are rejected.
- Stale online device becomes offline after configured timeout.
- Telemetry batch is validated and stored.
- Latest values and history appear on device detail.

### Photos
- User can open camera preview on supported HTTPS browser after granting permission.
- User can capture photo or choose from gallery.
- Photo appears in gallery and remains after reload.
- User can delete saved photo.
- Camera stops when dialog closes.

### AI
- User can ask text question and receive answer using selected model.
- User can analyze saved photo with image-capable model.
- Vision result appears in assistant conversation.
- Missing key, unsupported model, provider errors, and oversized images produce clear errors.
- AI communicates uncertainty and does not certify electrical safety from an image.

## 12. Implementation Status and Next Work

### Present in repository
- Device CRUD/list/detail/archive API and UI.
- Heartbeat token hashing and online/offline monitor.
- Telemetry ingest/latest/history endpoints and UI chart.
- Photo persistence and camera/gallery UI.
- OpenRouter text assistant.
- OpenRouter Vision endpoint and per-photo Analyze action.
- Browser-local OpenRouter model/key settings.

### Remaining improvements
1. Add automated tests for heartbeat, telemetry, photo limits, and AI Vision.
2. Add image-capability hints/filtering to model selection.
3. Move photo binaries to object storage when volume grows.
4. Add thumbnails and pagination beyond current 30-photo list.
5. Add configurable device metadata and component relationships.
6. Add secure authentication/authorization before multi-user use.
7. Add maintenance logs and reminders.
8. Add optional Firebase RTDB connector and per-device data mapping.
9. Improve Vision UX with dedicated analysis state, retry, and analysis history linked to source photo.
