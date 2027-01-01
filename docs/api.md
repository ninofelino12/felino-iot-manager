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

- `GET /devices?project_id=&search=&status=`
- `POST /devices`
- `PUT /devices/:id`
- `POST /devices/:id/archive` (sets status to `retired`)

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
