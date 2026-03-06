package main

import (
	"log"

	"github.com/yourname/qr-api/internal/config"
	"github.com/yourname/qr-api/internal/handler"
	"github.com/yourname/qr-api/internal/middleware"
	"github.com/yourname/qr-api/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	gin.SetMode(cfg.GinMode)
	r := gin.New()

	// Global middleware
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())

	// Serve generated QR images as static files
	r.Static("/qrcodes", cfg.QRDir)

	// Services
	qrSvc := service.NewQRService(cfg)

	// Register all routes
	handler.RegisterRoutes(r, qrSvc, cfg)

	log.Printf("🚀 QR Code API listening on %s", cfg.Port)
	if err := r.Run(cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
