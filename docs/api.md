# API Contract

Base path: `/api/v1`

## Health
- `GET /health`

## Projects
- `GET /projects?search=&status=&limit=&offset=`
- `POST /projects`
- `GET /projects/:id`
- `PUT /projects/:id`
- `POST /projects/:id/archive`

Status values: `planning`, `development`, `testing`, `active`, `maintenance`, `archived`.

## Devices

- `GET /devices?project_id=&search=&status=`
- `GET /devices/:id`
- `POST /devices`
- `PUT /devices/:id`
- `POST /devices/:id/archive` (sets status to `retired`)

Device status values: `registered`, `online`, `offline`, `maintenance`, `retired`.

### Create device

The create response includes `heartbeat_token` once. Store it securely in the device firmware configuration. It is not returned by list/detail/update APIs.

### Device heartbeat

- `POST /devices/heartbeat`

Request:

```json
{
  "device_key": "water-node-001",
  "token": "64-character-hex-token-from-create-response",
  "firmware_version": "1.0.2",
  "mac_address": "AA:BB:CC:DD:EE:FF"
}
```

Success response:

```json
{"status":"ok"}
```

A valid heartbeat sets the device to `online` (unless it is in `maintenance`), updates `last_seen`, and updates firmware/MAC when supplied. The backend marks online devices `offline` when no heartbeat is received within `DEVICE_OFFLINE_AFTER_SECONDS` (default 180 seconds, checked every 30 seconds). Retired devices cannot heartbeat. Invalid credentials return HTTP 401. The database stores only a SHA-256 hash of the token. Existing devices created before migration 004 have no heartbeat token and must be registered again or provisioned with a secure token before they can report.

### Photos

- `GET /devices/:id/photos`
- `POST /devices/:id/photos`
- `DELETE /devices/:id/photos/:photoId`

Photo upload JSON example:

```json
{"file_name":"esp32-panel.jpg","mime_type":"image/jpeg","data_base64":"BASE64_IMAGE_DATA"}
```

Only JPEG, PNG, and WebP are accepted. Maximum decoded image size: 3 MB.

## AI Device Assistant

- `POST /ai/device-assistant`

Request body accepts question, device, history, api_key, and model. The frontend settings page sends the locally stored key and selected model. Backend environment variables OPENROUTER_API_KEY and OPENROUTER_MODEL remain optional fallbacks.
