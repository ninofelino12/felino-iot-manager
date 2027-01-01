-- Per-device heartbeat credential. Only a SHA-256 hash is stored.
ALTER TABLE devices
    ADD COLUMN IF NOT EXISTS heartbeat_token_hash VARCHAR(64);

CREATE INDEX IF NOT EXISTS idx_devices_heartbeat_key
    ON devices(device_key);
