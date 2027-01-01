package repository

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
)

var ErrInvalidTelemetryDevice = errors.New("invalid telemetry device credentials")

type TelemetryRepository struct { db *pgxpool.Pool }

func NewTelemetryRepository(db *pgxpool.Pool) *TelemetryRepository {
    return &TelemetryRepository{db: db}
}

func (r *TelemetryRepository) Ingest(ctx context.Context, in models.TelemetryBatchInput) error {
    sum := sha256.Sum256([]byte(in.Token))
    tokenHash := hex.EncodeToString(sum[:])
    tx, err := r.db.Begin(ctx)
    if err != nil { return err }
    defer tx.Rollback(ctx)

    var deviceID string
    err = tx.QueryRow(ctx, `
        SELECT id::text FROM devices
        WHERE device_key=$1 AND heartbeat_token_hash=$2 AND status <> 'retired'
        FOR UPDATE
    `, strings.TrimSpace(in.DeviceKey), tokenHash).Scan(&deviceID)
    if errors.Is(err, pgx.ErrNoRows) { return ErrInvalidTelemetryDevice }
    if err != nil { return err }

    for _, reading := range in.Readings {
        _, err = tx.Exec(ctx, `
            INSERT INTO device_telemetry(device_id, metric_key, metric_label, value, unit)
            VALUES($1,$2,$3,$4,$5)
        `, deviceID, strings.TrimSpace(reading.Key), strings.TrimSpace(reading.Label), reading.Value, strings.TrimSpace(reading.Unit))
        if err != nil { return err }
    }
    _, err = tx.Exec(ctx, `UPDATE devices SET status=CASE WHEN status='maintenance' THEN status ELSE 'online' END, last_seen=NOW() WHERE id=$1`, deviceID)
    if err != nil { return err }
    if err := tx.Commit(ctx); err != nil { return err }
    return nil
}

func (r *TelemetryRepository) Latest(ctx context.Context, deviceID string) ([]models.TelemetryReading, error) {
    rows, err := r.db.Query(ctx, `
        SELECT DISTINCT ON(metric_key) id, metric_key, metric_label, value, unit, recorded_at
        FROM device_telemetry WHERE device_id=$1
        ORDER BY metric_key, recorded_at DESC
    `, deviceID)
    if err != nil { return nil, err }
    defer rows.Close()
    items := make([]models.TelemetryReading, 0)
    for rows.Next() {
        var item models.TelemetryReading
        if err := rows.Scan(&item.ID,&item.MetricKey,&item.MetricLabel,&item.Value,&item.Unit,&item.RecordedAt); err != nil { return nil, err }
        items = append(items, item)
    }
    return items, rows.Err()
}

func (r *TelemetryRepository) History(ctx context.Context, deviceID, metric string, limit int) ([]models.TelemetryReading, error) {
    rows, err := r.db.Query(ctx, `
        SELECT id, metric_key, metric_label, value, unit, recorded_at
        FROM device_telemetry
        WHERE device_id=$1 AND ($2='' OR metric_key=$2)
        ORDER BY recorded_at DESC LIMIT $3
    `, deviceID, metric, limit)
    if err != nil { return nil, err }
    defer rows.Close()
    items := make([]models.TelemetryReading, 0)
    for rows.Next() {
        var item models.TelemetryReading
        if err := rows.Scan(&item.ID,&item.MetricKey,&item.MetricLabel,&item.Value,&item.Unit,&item.RecordedAt); err != nil { return nil, err }
        items = append(items, item)
    }
    return items, rows.Err()
}
