package handlers

import (
 "encoding/base64"
 "errors"
 "net/http"
 "strings"
 "github.com/gin-gonic/gin"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
 "github.com/ninofelino12/felino-iot-manager/backend/internal/repository"
)

type DevicePhotoHandler struct { repo *repository.DevicePhotoRepository; db *pgxpool.Pool }
func NewDevicePhotoHandler(db *pgxpool.Pool)*DevicePhotoHandler{return &DevicePhotoHandler{repo:repository.NewDevicePhotoRepository(db),db:db}}
func (h *DevicePhotoHandler) List(c *gin.Context){
 var exists bool
 if err:=h.db.QueryRow(c.Request.Context(),`SELECT EXISTS(SELECT 1 FROM devices WHERE id=$1)`,c.Param("id")).Scan(&exists);err!=nil||!exists{c.JSON(http.StatusNotFound,gin.H{"error":"device not found"});return}
 items,err:=h.repo.List(c.Request.Context(),c.Param("id"));if err!=nil{c.JSON(500,gin.H{"error":"could not list photos"});return};c.JSON(200,gin.H{"data":items})
}
func (h *DevicePhotoHandler) Create(c *gin.Context){
 var in struct{FileName string `json:"file_name"`;MimeType string `json:"mime_type"`;DataBase64 string `json:"data_base64"`}
 if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid photo payload"});return}
 mime:=strings.ToLower(strings.TrimSpace(in.MimeType));if mime!="image/jpeg"&&mime!="image/png"&&mime!="image/webp"{c.JSON(400,gin.H{"error":"only JPEG, PNG, or WebP images are allowed"});return}
 raw,err:=base64.StdEncoding.DecodeString(in.DataBase64);if err!=nil||len(raw)==0||len(raw)>3*1024*1024{c.JSON(400,gin.H{"error":"photo must be valid and no larger than 3 MB"});return}
 var exists bool;if err:=h.db.QueryRow(c.Request.Context(),`SELECT EXISTS(SELECT 1 FROM devices WHERE id=$1)`,c.Param("id")).Scan(&exists);err!=nil||!exists{c.JSON(404,gin.H{"error":"device not found"});return}
 name:=strings.TrimSpace(in.FileName);if name==""{name="device-photo"}
 photo,err:=h.repo.Create(c.Request.Context(),c.Param("id"),name,mime,raw);if err!=nil{c.JSON(500,gin.H{"error":"could not save photo"});return};c.JSON(201,gin.H{"data":photo})
}

func (h *DevicePhotoHandler) Delete(c *gin.Context) {
 err := h.repo.Delete(c.Request.Context(), c.Param("id"), c.Param("photoId"))
 if errors.Is(err, pgx.ErrNoRows) { c.JSON(404, gin.H{"error":"photo not found"}); return }
 if err != nil { c.JSON(500, gin.H{"error":"could not delete photo"}); return }
 c.JSON(200, gin.H{"message":"photo deleted"})
}
