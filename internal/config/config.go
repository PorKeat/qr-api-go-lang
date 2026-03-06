package config

import (
	"os"
)

type Config struct {
	Port    string 
	GinMode string
	QRDir   string
	BaseURL string
}


func Load() *Config {
	return &Config{
		Port:    getEnv("PORT", ":8080"),
		GinMode: getEnv("GIN_MODE", "debug"),
		QRDir:   getEnv("QR_DIR", "./qrcodes"),
		BaseURL: getEnv("BASE_URL", "http://localhost:8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
