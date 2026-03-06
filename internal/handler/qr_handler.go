package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
	"github.com/yourname/qr-api/internal/service"
	"github.com/yourname/qr-api/pkg/response"
)


type QRHandler struct {
	svc *service.QRService
}

func newQRHandler(svc *service.QRService) *QRHandler {
	return &QRHandler{svc: svc}
}


type generateRequest struct {
	URL   string `json:"url"   binding:"required,url"`
	Size  int    `json:"size"`
	Level string `json:"level"`
}


type generateResponse struct {
	ImageURL string `json:"image_url"`
	Filename string `json:"filename"`
}


func (h *QRHandler) Generate(c *gin.Context) {
	var req generateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.svc.Generate(req.URL, req.Size, req.Level)
	if err != nil {
		response.InternalError(c, "failed to generate QR code: "+err.Error())
		return
	}

	response.Created(c, generateResponse{
		ImageURL: result.ImageURL,
		Filename: result.Filename,
	})
}

func (h *QRHandler) ImageDirect(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		response.BadRequest(c, "'url' query param is required")
		return
	}

	size := 256
	if s := c.Query("size"); s != "" {
		var parsed int
		if _, err := fmt.Sscanf(s, "%d", &parsed); err == nil && parsed > 0 {
			size = parsed
		}
	}

	level := parseLevel(c.Query("level"))
	png, err := qrcode.Encode(url, level, size)
	if err != nil {
		response.InternalError(c, "failed to generate QR code")
		return
	}

	c.Data(http.StatusOK, "image/png", png)
}


func parseLevel(level string) qrcode.RecoveryLevel {
	switch level {
	case "L":
		return qrcode.Low
	case "Q":
		return qrcode.High
	case "H":
		return qrcode.Highest
	default:
		return qrcode.Medium
	}
}
