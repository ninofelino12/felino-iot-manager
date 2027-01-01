# API Contract (Phase 1)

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

Example create payload:

```json
{
  "name": "PDAM Monitoring",
  "slug": "pdam-monitoring",
  "description": "Water monitoring data logger",
  "category": "data-logger",
  "status": "development"
}
```

## Devices

- `GET /devices?project_id=&search=&status=` (searches name, key, board, location, and project)
- `GET /devices/:id`
- `POST /devices`
- `PUT /devices/:id`
- `POST /devices/:id/archive` (sets status to `retired`)

Device detail supports editing all registered specifications and status. Archived devices remain in the inventory and can be found by filtering status to retired.

Example create payload:

```json
{
  "project_id": "PROJECT_UUID",
  "name": "ESP32 Water Level Node 01",
  "device_key": "water-node-001",
  "board_type": "ESP32 DevKit",
  "chip_model": "ESP32",
  "firmware_version": "v1.0.0",
  "location": "Panel pompa 1",
  "status": "registered"
}
```

Device status values: `registered`, `online`, `offline`, `maintenance`, `retired`.

## Device detail and photos

- `GET /devices/:id`
- `GET /devices/:id/photos`
- `POST /devices/:id/photos`
- `DELETE /devices/:id/photos/:photoId`

Photo upload JSON example:

```json
{"file_name":"esp32-panel.jpg","mime_type":"image/jpeg","data_base64":"BASE64_IMAGE_DATA"}
```

Only JPEG, PNG, and WebP are accepted. Maximum decoded image size: 3 MB. The device detail page supports camera capture, gallery selection, preview, and deletion.

## AI Device Assistant

- `POST /ai/device-assistant`

Request body accepts question, device, history, api_key, and model. The frontend settings page sends the locally stored key and selected model. Backend environment variables OPENROUTER_API_KEY and OPENROUTER_MODEL remain optional fallbacks.
