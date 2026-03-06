package service

import (
	"fmt"
	"os"
	"path/filepath"
	"github.com/skip2/go-qrcode"
	"github.com/yourname/qr-api/internal/config"
)

type QRService struct {
	cfg *config.Config
}

type GenerateResult struct {
	ImageURL string `json:"image_url"` // publicly accessible URL
	Filename string `json:"filename"`  // stored file name
}


func NewQRService(cfg *config.Config) *QRService {
	os.MkdirAll(cfg.QRDir, 0755)
	return &QRService{cfg: cfg}
}

func (s *QRService) Generate(url string, size int, level string) (*GenerateResult, error) {
	if size <= 0 {
		size = 256
	}

	rl := parseLevel(level)

	png, err := qrcode.Encode(url, rl, size)
	if err != nil {
		return nil, fmt.Errorf("encode qr: %w", err)
	}

	filename := fmt.Sprintf("qr_%x.png", fnv32(url+level+fmt.Sprint(size)))
	filePath := filepath.Join(s.cfg.QRDir, filename)

	if err := os.WriteFile(filePath, png, 0644); err != nil {
		return nil, fmt.Errorf("write file: %w", err)
	}

	imageURL := fmt.Sprintf("%s/qrcodes/%s", s.cfg.BaseURL, filename)

	return &GenerateResult{
		ImageURL: imageURL,
		Filename: filename,
	}, nil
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


func fnv32(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}
