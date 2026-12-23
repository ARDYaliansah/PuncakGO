package config

import (
	"os"
	"strings"
)

const DefaultDevSecret = "puncakgo-dev-secret-ganti-di-produksi"

// Config menyimpan konfigurasi runtime aplikasi PuncakGo.
type Config struct {
	Address       string
	DBPath        string
	SessionSecret string
	MigrationsDir string
	AppEnv        string
	CookieSecure  bool
	AdminEmail        string
	AdminPassword     string
	PokdarwisEmail    string
	PokdarwisPassword string
}

// IsProduction mengembalikan true jika APP_ENV diset ke production.
func (c Config) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), "production")
}

// IsDefaultSecret mengembalikan true jika SESSION_SECRET masih memakai nilai bawaan dev.
func (c Config) IsDefaultSecret() bool {
	return strings.TrimSpace(c.SessionSecret) == "" || c.SessionSecret == DefaultDevSecret
}

// Load memuat konfigurasi dari variabel lingkungan dengan nilai bawaan yang aman untuk pengembangan.
func Load() Config {
	addr := "127.0.0.1:8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	} else if customAddr := os.Getenv("APP_ADDR"); customAddr != "" {
		addr = customAddr
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/puncakgo.db"
	}

	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		secret = DefaultDevSecret
	}

	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "db/migrations"
	}

	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = "development"
	}

	cookieSecure := strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "true") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "1")

	return Config{
		Address:           addr,
		DBPath:            dbPath,
		SessionSecret:     secret,
		MigrationsDir:     migrationsDir,
		AppEnv:            appEnv,
		CookieSecure:      cookieSecure,
		AdminEmail:        strings.TrimSpace(os.Getenv("ADMIN_EMAIL")),
		AdminPassword:     os.Getenv("ADMIN_PASSWORD"),
		PokdarwisEmail:    strings.TrimSpace(os.Getenv("POKDARWIS_EMAIL")),
		PokdarwisPassword: os.Getenv("POKDARWIS_PASSWORD"),
	}
}
