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
