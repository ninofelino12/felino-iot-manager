package models

import "time"

type DevicePhoto struct {
 ID string `json:"id"`
 DeviceID string `json:"device_id"`
 FileName string `json:"file_name"`
 MimeType string `json:"mime_type"`
 DataURL string `json:"data_url"`
 CreatedAt time.Time `json:"created_at"`
}
