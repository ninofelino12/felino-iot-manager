CREATE TABLE IF NOT EXISTS devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name VARCHAR(200) NOT NULL,
    device_key VARCHAR(120) NOT NULL UNIQUE,
    board_type VARCHAR(80) NOT NULL,
    chip_model VARCHAR(80) NOT NULL DEFAULT '',
    hardware_revision VARCHAR(80) NOT NULL DEFAULT '',
    mac_address VARCHAR(32),
    firmware_version VARCHAR(80) NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'registered'
        CHECK (status IN ('registered','online','offline','maintenance','retired')),
    last_seen TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_devices_project_id ON devices(project_id);
CREATE INDEX IF NOT EXISTS idx_devices_status ON devices(status);
CREATE INDEX IF NOT EXISTS idx_devices_updated_at ON devices(updated_at DESC);

DROP TRIGGER IF EXISTS devices_set_updated_at ON devices;
CREATE TRIGGER devices_set_updated_at
BEFORE UPDATE ON devices
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
