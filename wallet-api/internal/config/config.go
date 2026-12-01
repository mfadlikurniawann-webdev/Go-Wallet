// Package config membaca konfigurasi dari environment variable.
//
// KEAMANAN: tidak ada secret (password database, JWT secret) yang ditulis di kode.
// Semua dibaca dari environment / file .env yang TIDAK ikut di-commit ke Git.
// Lihat .env.example di root repo untuk daftar variabelnya.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const minJWTSecretLength = 32

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	RiskServiceURL string // kosong = risk check dimatikan
}

// Load membaca konfigurasi. Program menolak jalan kalau secret wajib tidak diisi,
// supaya tidak pernah ada server yang tidak sengaja jalan dengan secret lemah/default.
func Load() (Config, error) {
	// Muat file .env kalau ada (untuk development lokal).
	// Di Docker/production, env var diisi langsung, jadi file ini boleh tidak ada.
	// Dicoba satu per satu, karena godotenv.Load(a, b) langsung berhenti
	// kalau file a tidak ada, tanpa mencoba file b.
	// ".env" = dijalankan dari root repo, "../.env" = dijalankan dari folder wallet-api.
	for _, path := range []string{".env", "../.env"} {
		if godotenv.Load(path) == nil {
			break
		}
	}

	cfg := Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		RiskServiceURL: os.Getenv("RISK_SERVICE_URL"),
	}

	var errs []error
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL wajib diisi"))
	}
	if len(cfg.JWTSecret) < minJWTSecretLength {
		errs = append(errs, fmt.Errorf("JWT_SECRET wajib diisi, minimal %d karakter", minJWTSecretLength))
	}
	if strings.Contains(strings.ToLower(cfg.JWTSecret), "ganti") {
		errs = append(errs, errors.New("JWT_SECRET masih berisi contoh dari .env.example, ganti dengan nilai acak"))
	}
	if len(errs) > 0 {
		return Config{}, fmt.Errorf("konfigurasi tidak valid (cek file .env): %w", errors.Join(errs...))
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
