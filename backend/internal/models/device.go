package models

import "time"

type Device struct {
    ID               string     `json:"id"`
    ProjectID        string     `json:"project_id"`
    ProjectName      string     `json:"project_name"`
    Name             string     `json:"name"`
    DeviceKey        string     `json:"device_key"`
    BoardType        string     `json:"board_type"`
    ChipModel        string     `json:"chip_model"`
    HardwareRevision string     `json:"hardware_revision"`
    MACAddress       *string    `json:"mac_address,omitempty"`
    FirmwareVersion  string     `json:"firmware_version"`
    Location         string     `json:"location"`
    Status           string     `json:"status"`
    LastSeen         *time.Time `json:"last_seen,omitempty"`
    HeartbeatToken   string     `json:"heartbeat_token,omitempty"`
    CreatedAt        time.Time  `json:"created_at"`
    UpdatedAt        time.Time  `json:"updated_at"`
}

type DeviceInput struct {
    ProjectID        string  `json:"project_id" binding:"required,uuid"`
    Name             string  `json:"name" binding:"required,min=2,max=200"`
    DeviceKey        string  `json:"device_key" binding:"required,min=2,max=120"`
    BoardType        string  `json:"board_type" binding:"required,max=80"`
    ChipModel        string  `json:"chip_model"`
    HardwareRevision string  `json:"hardware_revision"`
    MACAddress       *string `json:"mac_address"`
    FirmwareVersion  string  `json:"firmware_version"`
    Location         string  `json:"location"`
    Status           string  `json:"status"`
}

type DeviceHeartbeatInput struct {
    DeviceKey       string  `json:"device_key" binding:"required,min=2,max=120"`
    Token           string  `json:"token" binding:"required,min=32,max=128"`
    FirmwareVersion string  `json:"firmware_version" binding:"max=80"`
    MACAddress      *string `json:"mac_address"`
}
