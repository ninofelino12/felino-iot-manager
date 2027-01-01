package repository

import (
 "context"
 "encoding/base64"
 "fmt"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
)

type DevicePhotoRepository struct { db *pgxpool.Pool }
func NewDevicePhotoRepository(db *pgxpool.Pool) *DevicePhotoRepository { return &DevicePhotoRepository{db:db} }

func (r *DevicePhotoRepository) List(ctx context.Context, deviceID string) ([]models.DevicePhoto,error) {
 rows,err:=r.db.Query(ctx,`SELECT id::text,device_id::text,file_name,mime_type,image_data,created_at FROM device_photos WHERE device_id=$1 ORDER BY created_at DESC LIMIT 30`,deviceID)
 if err!=nil{return nil,err}; defer rows.Close()
 result:=make([]models.DevicePhoto,0)
 for rows.Next(){ var p models.DevicePhoto; var raw []byte
  if err:=rows.Scan(&p.ID,&p.DeviceID,&p.FileName,&p.MimeType,&raw,&p.CreatedAt);err!=nil{return nil,err}
  p.DataURL=fmt.Sprintf("data:%s;base64,%s",p.MimeType,base64.StdEncoding.EncodeToString(raw)); result=append(result,p)
 }
 return result,rows.Err()
}
func (r *DevicePhotoRepository) Create(ctx context.Context,deviceID,fileName,mimeType string,data []byte)(models.DevicePhoto,error){
 var p models.DevicePhoto
 err:=r.db.QueryRow(ctx,`INSERT INTO device_photos(device_id,file_name,mime_type,image_data) VALUES($1,$2,$3,$4) RETURNING id::text,device_id::text,file_name,mime_type,created_at`,deviceID,fileName,mimeType,data).Scan(&p.ID,&p.DeviceID,&p.FileName,&p.MimeType,&p.CreatedAt)
 return p,err
}

func (r *DevicePhotoRepository) Delete(ctx context.Context, deviceID, photoID string) error {
 tag, err := r.db.Exec(ctx, `DELETE FROM device_photos WHERE id=$1 AND device_id=$2`, photoID, deviceID)
 if err != nil { return err }
 if tag.RowsAffected()==0 { return pgx.ErrNoRows }
 return nil
}
