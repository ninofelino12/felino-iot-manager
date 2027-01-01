package handlers

import (
    "errors"
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/repository"
)

type DeviceHandler struct { repo *repository.DeviceRepository }

func NewDeviceHandler(repo *repository.DeviceRepository) *DeviceHandler { return &DeviceHandler{repo: repo} }

func (h *DeviceHandler) Get(c *gin.Context) {
    d, err := h.repo.Get(c.Request.Context(), c.Param("id"))
    if errors.Is(err, repository.ErrDeviceNotFound) { c.JSON(http.StatusNotFound, gin.H{"error":"device not found"}); return }
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"could not load device"}); return }
    c.JSON(http.StatusOK, gin.H{"data":d})
}

func (h *DeviceHandler) List(c *gin.Context) {
    items, err := h.repo.List(c.Request.Context(), c.Query("project_id"), c.Query("search"), c.Query("status"))
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"could not list devices"}); return }
    c.JSON(http.StatusOK, gin.H{"data":items})
}

func (h *DeviceHandler) Create(c *gin.Context) {
    var in models.DeviceInput
    if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()}); return }
    d, err := h.repo.Create(c.Request.Context(), in)
    if err != nil { c.JSON(http.StatusConflict, gin.H{"error":"could not create device; check project and unique device_key"}); return }
    c.JSON(http.StatusCreated, gin.H{"data":d, "message":"Save the heartbeat_token now. It is only returned when the device is created."})
}

func (h *DeviceHandler) Heartbeat(c *gin.Context) {
    var in models.DeviceHeartbeatInput
    if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()}); return }
    if err := h.repo.Heartbeat(c.Request.Context(), in); errors.Is(err, repository.ErrDeviceNotFound) {
        c.JSON(http.StatusUnauthorized, gin.H{"error":"invalid device credentials or retired device"})
        return
    } else if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error":"could not update device heartbeat"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status":"ok"})
}

func (h *DeviceHandler) Update(c *gin.Context) {
    var in models.DeviceInput
    if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()}); return }
    d, err := h.repo.Update(c.Request.Context(), c.Param("id"), in)
    if errors.Is(err, repository.ErrDeviceNotFound) { c.JSON(http.StatusNotFound, gin.H{"error":"device not found"}); return }
    if err != nil { c.JSON(http.StatusConflict, gin.H{"error":"could not update device"}); return }
    c.JSON(http.StatusOK, gin.H{"data":d})
}

func (h *DeviceHandler) Archive(c *gin.Context) {
    err := h.repo.Archive(c.Request.Context(), c.Param("id"))
    if errors.Is(err, repository.ErrDeviceNotFound) { c.JSON(http.StatusNotFound, gin.H{"error":"device not found"}); return }
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"could not retire device"}); return }
    c.JSON(http.StatusOK, gin.H{"message":"device retired"})
}
