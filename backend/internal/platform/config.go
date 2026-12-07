package platform

import (
	"log/slog"
	"os"
	"strings"
)

// Config berisi konfigurasi layanan yang dibaca dari environment variable.
type Config struct {
	Service     string
	Port        string
	DatabaseURL string
	NATSURL     string
	LogLevel    slog.Level
	Peers       map[string]string // URL layanan lain, mis. Peers["rekening"]
}

func Load(service, defaultPort string) Config {
	cfg := Config{
		Service:     service,
		Port:        getenv("APP_PORT", defaultPort),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		NATSURL:     os.Getenv("NATS_URL"),
		LogLevel:    slog.LevelInfo,
		Peers:       map[string]string{},
	}
	switch os.Getenv("LOG_LEVEL") {
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "warn":
		cfg.LogLevel = slog.LevelWarn
	case "error":
		cfg.LogLevel = slog.LevelError
	}
	for _, nama := range []string{"nasabah", "rekening", "transaksi", "notifikasi", "audit"} {
		if v := os.Getenv(strings.ToUpper(nama) + "_URL"); v != "" {
			cfg.Peers[nama] = v
		}
	}
	return cfg
}

func getenv(kunci, bawaan string) string {
	if v := os.Getenv(kunci); v != "" {
		return v
	}
	return bawaan
}
