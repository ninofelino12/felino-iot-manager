package main

import (
    "context"
    "log"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/ninofelino12/felino-iot-manager/backend/internal/handlers"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/repository"
)

func main() {
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" { log.Fatal("DATABASE_URL is required") }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    pool, err := pgxpool.New(ctx, dsn)
    if err != nil { log.Fatalf("connect database: %v", err) }
    defer pool.Close()
    if err := pool.Ping(ctx); err != nil { log.Fatalf("ping database: %v", err) }

    config := cors.DefaultConfig()
    config.AllowOrigins = strings.Split(getEnv("CORS_ORIGINS", "http://localhost:5173"), ",")
    config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
    config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
    config.AllowCredentials = true

    router := gin.New()
    router.Use(gin.Logger(), gin.Recovery(), cors.New(config))
    projectHandler := handlers.NewProjectHandler(repository.NewProjectRepository(pool))
    devicePhotoHandler := handlers.NewDevicePhotoHandler(pool)
    aiHandler := handlers.NewAIHandler()
    deviceRepo := repository.NewDeviceRepository(pool)
    deviceHandler := handlers.NewDeviceHandler(deviceRepo)
    telemetryHandler := handlers.NewTelemetryHandler(deviceRepo, repository.NewTelemetryRepository(pool))

    api := router.Group("/api/v1")
    api.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status":"ok", "service":"felino-iot-manager-api"}) })
    api.GET("/projects", projectHandler.List)
    api.POST("/projects", projectHandler.Create)
    api.GET("/projects/:id", projectHandler.Get)
    api.PUT("/projects/:id", projectHandler.Update)
    api.POST("/projects/:id/archive", projectHandler.Archive)
    api.GET("/devices", deviceHandler.List)
    api.POST("/devices/telemetry", telemetryHandler.Ingest)
    api.GET("/devices/:id", deviceHandler.Get)
    api.GET("/devices/:id/telemetry/latest", telemetryHandler.Latest)
    api.GET("/devices/:id/telemetry", telemetryHandler.History)
    api.GET("/devices/:id/photos", devicePhotoHandler.List)
    api.POST("/devices/:id/photos", devicePhotoHandler.Create)
    api.DELETE("/devices/:id/photos/:photoId", devicePhotoHandler.Delete)
    api.POST("/devices/heartbeat", deviceHandler.Heartbeat)
    api.POST("/ai/device-assistant", aiHandler.Ask)
    api.POST("/ai/device-vision", aiHandler.Vision)
    api.POST("/devices", deviceHandler.Create)
    api.PUT("/devices/:id", deviceHandler.Update)
    api.POST("/devices/:id/archive", deviceHandler.Archive)

    go monitorDeviceStatus(pool)

    port := getEnv("PORT", "8080")
    log.Printf("Felino IoT Manager API listening on :%s", port)
    if err := router.Run(":" + port); err != nil { log.Fatal(err) }
}

func monitorDeviceStatus(pool *pgxpool.Pool) {
    seconds, err := strconv.Atoi(getEnv("DEVICE_OFFLINE_AFTER_SECONDS", "180"))
    if err != nil || seconds < 30 { seconds = 180 }
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    for range ticker.C {
        ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
        _, err := pool.Exec(ctx, `
            UPDATE devices
            SET status='offline'
            WHERE status='online'
              AND last_seen IS NOT NULL
              AND last_seen < NOW() - ($1 * INTERVAL '1 second')
        `, seconds)
        cancel()
        if err != nil { log.Printf("device offline monitor: %v", err) }
    }
}

func getEnv(key, fallback string) string {
    if value := os.Getenv(key); value != "" { return value }
    return fallback
}
