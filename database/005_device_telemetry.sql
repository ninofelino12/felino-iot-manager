-- Time-series sensor readings reported by registered IoT devices.
CREATE TABLE IF NOT EXISTS device_telemetry (
    id BIGSERIAL PRIMARY KEY,
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    metric_key VARCHAR(80) NOT NULL,
    metric_label VARCHAR(120) NOT NULL DEFAULT '',
    value DOUBLE PRECISION NOT NULL,
    unit VARCHAR(24) NOT NULL DEFAULT '',
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_device_telemetry_device_metric_time
    ON device_telemetry(device_id, metric_key, recorded_at DESC);
CREATE INDEX IF NOT EXISTS idx_device_telemetry_device_time
    ON device_telemetry(device_id, recorded_at DESC);
