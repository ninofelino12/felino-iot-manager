package repository

import (
    "context"
    "crypto/rand"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
)

var ErrDeviceNotFound = errors.New("device not found")

type DeviceRepository struct { db *pgxpool.Pool }

func NewDeviceRepository(db *pgxpool.Pool) *DeviceRepository { return &DeviceRepository{db: db} }

const deviceSelect = `SELECT d.id::text, d.project_id::text, p.name, d.name, d.device_key,
 d.board_type, d.chip_model, d.hardware_revision, d.mac_address, d.firmware_version,
 d.location, d.status, d.last_seen, d.created_at, d.updated_at
 FROM devices d JOIN projects p ON p.id=d.project_id`

func (r *DeviceRepository) List(ctx context.Context, projectID, search, status string) ([]models.Device, error) {
    rows, err := r.db.Query(ctx, deviceSelect+`
 WHERE ($1='' OR d.project_id::text=$1)
 AND ($2='' OR d.name ILIKE '%'||$2||'%' OR d.device_key ILIKE '%'||$2||'%' OR d.board_type ILIKE '%'||$2||'%' OR d.location ILIKE '%'||$2||'%' OR p.name ILIKE '%'||$2||'%')
 AND ($3='' OR d.status=$3)
 ORDER BY d.updated_at DESC LIMIT 200`, projectID, search, status)
    if err != nil { return nil, err }
    defer rows.Close()
    items := make([]models.Device, 0)
    for rows.Next() {
        var d models.Device
        if err := rows.Scan(&d.ID,&d.ProjectID,&d.ProjectName,&d.Name,&d.DeviceKey,&d.BoardType,&d.ChipModel,&d.HardwareRevision,&d.MACAddress,&d.FirmwareVersion,&d.Location,&d.Status,&d.LastSeen,&d.CreatedAt,&d.UpdatedAt); err != nil { return nil, err }
        items = append(items,d)
    }
    return items, rows.Err()
}

func (r *DeviceRepository) Get(ctx context.Context, id string) (models.Device, error) {
    var d models.Device
    err := r.db.QueryRow(ctx, deviceSelect+" WHERE d.id=$1", id).Scan(&d.ID,&d.ProjectID,&d.ProjectName,&d.Name,&d.DeviceKey,&d.BoardType,&d.ChipModel,&d.HardwareRevision,&d.MACAddress,&d.FirmwareVersion,&d.Location,&d.Status,&d.LastSeen,&d.CreatedAt,&d.UpdatedAt)
    if errors.Is(err, pgx.ErrNoRows) { return d, ErrDeviceNotFound }
    return d, err
}

func newHeartbeatToken() (string, string, error) {
    raw := make([]byte, 32)
    if _, err := rand.Read(raw); err != nil { return "", "", err }
    token := hex.EncodeToString(raw)
    sum := sha256.Sum256([]byte(token))
    return token, hex.EncodeToString(sum[:]), nil
}

func (r *DeviceRepository) Create(ctx context.Context, in models.DeviceInput) (models.Device, error) {
    status := in.Status
    if status == "" || !validDeviceStatus(status) { status = "registered" }
    token, tokenHash, err := newHeartbeatToken()
    if err != nil { return models.Device{}, err }
    var d models.Device
    err = r.db.QueryRow(ctx, `
 INSERT INTO devices (project_id,name,device_key,board_type,chip_model,hardware_revision,mac_address,firmware_version,location,status,heartbeat_token_hash)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
 RETURNING id::text,project_id::text,'',name,device_key,board_type,chip_model,hardware_revision,mac_address,firmware_version,location,status,last_seen,created_at,updated_at`,
        in.ProjectID,in.Name,strings.TrimSpace(in.DeviceKey),in.BoardType,in.ChipModel,in.HardwareRevision,in.MACAddress,in.FirmwareVersion,in.Location,status,tokenHash).
        Scan(&d.ID,&d.ProjectID,&d.ProjectName,&d.Name,&d.DeviceKey,&d.BoardType,&d.ChipModel,&d.HardwareRevision,&d.MACAddress,&d.FirmwareVersion,&d.Location,&d.Status,&d.LastSeen,&d.CreatedAt,&d.UpdatedAt)
    if err == nil {
        _ = r.db.QueryRow(ctx, `SELECT name FROM projects WHERE id=$1`, d.ProjectID).Scan(&d.ProjectName)
        d.HeartbeatToken = token
    }
    return d, err
}

func (r *DeviceRepository) Update(ctx context.Context, id string, in models.DeviceInput) (models.Device, error) {
    status := in.Status
    if status == "" || !validDeviceStatus(status) { status = "registered" }
    var d models.Device
    err := r.db.QueryRow(ctx, `
 UPDATE devices SET project_id=$2,name=$3,device_key=$4,board_type=$5,chip_model=$6,hardware_revision=$7,mac_address=$8,firmware_version=$9,location=$10,status=$11
 WHERE id=$1
 RETURNING id::text,project_id::text,'',name,device_key,board_type,chip_model,hardware_revision,mac_address,firmware_version,location,status,last_seen,created_at,updated_at`,
        id,in.ProjectID,in.Name,strings.TrimSpace(in.DeviceKey),in.BoardType,in.ChipModel,in.HardwareRevision,in.MACAddress,in.FirmwareVersion,in.Location,status).
        Scan(&d.ID,&d.ProjectID,&d.ProjectName,&d.Name,&d.DeviceKey,&d.BoardType,&d.ChipModel,&d.HardwareRevision,&d.MACAddress,&d.FirmwareVersion,&d.Location,&d.Status,&d.LastSeen,&d.CreatedAt,&d.UpdatedAt)
    if errors.Is(err, pgx.ErrNoRows) { return d, ErrDeviceNotFound }
    if err == nil { _ = r.db.QueryRow(ctx, `SELECT name FROM projects WHERE id=$1`, d.ProjectID).Scan(&d.ProjectName) }
    return d, err
}

func (r *DeviceRepository) Heartbeat(ctx context.Context, in models.DeviceHeartbeatInput) error {
    sum := sha256.Sum256([]byte(in.Token))
    tokenHash := hex.EncodeToString(sum[:])
    tag, err := r.db.Exec(ctx, `
 UPDATE devices
 SET status=CASE WHEN status='maintenance' THEN status ELSE 'online' END, last_seen=NOW(),
     firmware_version=CASE WHEN $3='' THEN firmware_version ELSE $3 END,
     mac_address=COALESCE($4,mac_address)
 WHERE device_key=$1 AND heartbeat_token_hash=$2 AND status <> 'retired'`,
        strings.TrimSpace(in.DeviceKey), tokenHash, strings.TrimSpace(in.FirmwareVersion), in.MACAddress)
    if err != nil { return err }
    if tag.RowsAffected() == 0 { return ErrDeviceNotFound }
    return nil
}

func (r *DeviceRepository) Archive(ctx context.Context, id string) error {
    tag, err := r.db.Exec(ctx, `UPDATE devices SET status='retired' WHERE id=$1`, id)
    if err != nil { return err }
    if tag.RowsAffected()==0 { return ErrDeviceNotFound }
    return nil
}

func validDeviceStatus(s string) bool {
    switch s { case "registered","online","offline","maintenance","retired": return true }
    return false
}
