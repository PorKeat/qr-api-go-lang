package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yourname/qr-api/internal/config"
	"github.com/yourname/qr-api/internal/service"
	"path/filepath"
)

func RegisterRoutes(r *gin.Engine, qrSvc *service.QRService, cfg *config.Config) {
	qrHandler := newQRHandler(qrSvc)

	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join("web", "index.html"))
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "version": "1.0.0"})
	})

	v1 := r.Group("/v1")
	{
		qr := v1.Group("/qr")
		{
			qr.POST("/generate", qrHandler.Generate)
			qr.GET("/image", qrHandler.ImageDirect)
		}
	}

	r.Static("/static", "web")
}