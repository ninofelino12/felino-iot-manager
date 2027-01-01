package handlers

import (
    "math"
    "net/http"
    "regexp"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/repository"
)

var metricKeyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{0,79}$`)

type TelemetryHandler struct {
    devices *repository.DeviceRepository
    telemetry *repository.TelemetryRepository
}

func NewTelemetryHandler(devices *repository.DeviceRepository, telemetry *repository.TelemetryRepository) *TelemetryHandler {
    return &TelemetryHandler{devices: devices, telemetry: telemetry}
}

func (h *TelemetryHandler) Ingest(c *gin.Context) {
    var in models.TelemetryBatchInput
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    for _, reading := range in.Readings {
        if !metricKeyPattern.MatchString(reading.Key) || math.IsNaN(reading.Value) || math.IsInf(reading.Value, 0) {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid metric key or numeric value"})
            return
        }
    }
    if err := h.telemetry.Ingest(c.Request.Context(), in); err != nil {
        if err == repository.ErrInvalidTelemetryDevice {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid device credentials or retired device"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not store telemetry"})
        return
    }
    c.JSON(http.StatusAccepted, gin.H{"status": "accepted", "stored": len(in.Readings)})
}

func (h *TelemetryHandler) Latest(c *gin.Context) {
    if _, err := h.devices.Get(c.Request.Context(), c.Param("id")); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
        return
    }
    items, err := h.telemetry.Latest(c.Request.Context(), c.Param("id"))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load latest telemetry"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *TelemetryHandler) History(c *gin.Context) {
    if _, err := h.devices.Get(c.Request.Context(), c.Param("id")); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "device not found"})
        return
    }
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
    if limit < 1 { limit = 1 }
    if limit > 500 { limit = 500 }
    items, err := h.telemetry.History(c.Request.Context(), c.Param("id"), c.Query("metric"), limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load telemetry history"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"data": items})
}
