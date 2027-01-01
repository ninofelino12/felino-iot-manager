package models

import "time"

type TelemetryReadingInput struct {
    Key   string  `json:"key" binding:"required,min=1,max=80"`
    Label string  `json:"label" binding:"max=120"`
    Value float64 `json:"value"`
    Unit  string  `json:"unit" binding:"max=24"`
}

type TelemetryBatchInput struct {
    DeviceKey string                  `json:"device_key" binding:"required,min=2,max=120"`
    Token     string                  `json:"token" binding:"required,min=32,max=128"`
    Readings  []TelemetryReadingInput `json:"readings" binding:"required,min=1,max=40,dive"`
}

type TelemetryReading struct {
    ID         int64     `json:"id"`
    MetricKey  string    `json:"metric_key"`
    MetricLabel string   `json:"metric_label"`
    Value      float64   `json:"value"`
    Unit       string    `json:"unit"`
    RecordedAt time.Time `json:"recorded_at"`
}
