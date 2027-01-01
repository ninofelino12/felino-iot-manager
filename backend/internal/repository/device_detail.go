package repository

import (
 "context"
 "errors"
 "github.com/jackc/pgx/v5"
 "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
)

func (r *DeviceRepository) Get(ctx context.Context, id string) (models.Device, error) {
 var d models.Device
 err := r.db.QueryRow(ctx, deviceSelect+" WHERE d.id=$1", id).Scan(
  &d.ID,&d.ProjectID,&d.ProjectName,&d.Name,&d.DeviceKey,&d.BoardType,&d.ChipModel,
  &d.HardwareRevision,&d.MACAddress,&d.FirmwareVersion,&d.Location,&d.Status,
  &d.LastSeen,&d.CreatedAt,&d.UpdatedAt)
 if errors.Is(err, pgx.ErrNoRows) { return d, ErrDeviceNotFound }
 return d, err
}
