CREATE TABLE IF NOT EXISTS device_photos (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
 file_name VARCHAR(255) NOT NULL DEFAULT 'device-photo.jpg',
 mime_type VARCHAR(80) NOT NULL DEFAULT 'image/jpeg',
 image_data BYTEA NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_device_photos_device_id ON device_photos(device_id, created_at DESC);
