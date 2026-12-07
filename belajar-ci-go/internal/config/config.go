package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const defaultSessionSecret = "default-secret-change-me"

type Config struct {
	AppEnv  string // development | production
	BaseURL string // dipakai untuk redirect finish pembayaran

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	ServerPort string

	SessionSecret string
	CookieSecure  bool

	UploadDir     string
	UploadMaxSize int64

	MidtransServerKey  string
	MidtransClientKey  string
	MidtransProduction bool
}

func Load() *Config {
	appEnv := getEnv("APP_ENV", "development")
	production := appEnv == "production"

	return &Config{
		AppEnv:  appEnv,
		BaseURL: strings.TrimRight(getEnv("BASE_URL", "http://localhost:8800"), "/"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "belajar_ci"),

		ServerPort: getEnv("SERVER_PORT", "8800"),

		SessionSecret: getEnv("SESSION_SECRET", ""),
		CookieSecure:  getEnvBool("SESSION_COOKIE_SECURE", production),

		UploadDir:     getEnv("UPLOAD_DIR", "./static/upload"),
		UploadMaxSize: getEnvInt64("UPLOAD_MAX_SIZE", 2097152), // 2MB

		MidtransServerKey:  getEnv("MIDTRANS_SERVER_KEY", ""),
		MidtransClientKey:  getEnv("MIDTRANS_CLIENT_KEY", ""),
		MidtransProduction: getEnvBool("MIDTRANS_PRODUCTION", false),
	}
}

// Validate gagal cepat (fail fast) kalau konfigurasi tidak aman untuk dijalankan.
func (c *Config) Validate() error {
	if c.SessionSecret == "" {
		return fmt.Errorf("SESSION_SECRET belum di-set — jalankan `openssl rand -hex 32` dan taruh di .env")
	}
	if c.SessionSecret == defaultSessionSecret {
		return fmt.Errorf("SESSION_SECRET masih memakai nilai default yang publik — ganti dengan `openssl rand -hex 32`")
	}
	if len(c.SessionSecret) < 32 {
		return fmt.Errorf("SESSION_SECRET terlalu pendek (%d karakter), minimal 32 karakter", len(c.SessionSecret))
	}
	if c.AppEnv == "production" && !c.CookieSecure {
		return fmt.Errorf("SESSION_COOKIE_SECURE harus true di production (HTTPS)")
	}
	return nil
}

// PaymentGatewayEnabled menandakan kredensial Midtrans tersedia.
func (c *Config) PaymentGatewayEnabled() bool {
	return c.MidtransServerKey != "" && c.MidtransClientKey != ""
}

func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName +
		"?parseTime=true&charset=utf8mb4&loc=Asia%2FJakarta&collation=utf8mb4_unicode_ci"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
