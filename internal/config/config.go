package config

import "os"

// Config menyimpan konfigurasi runtime aplikasi PuncakGo.
type Config struct {
	Address       string
	DBPath        string
	SessionSecret string
	MigrationsDir string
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
		secret = "puncakgo-dev-secret-ganti-di-produksi"
	}

	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "db/migrations"
	}

	return Config{
		Address:       addr,
		DBPath:        dbPath,
		SessionSecret: secret,
		MigrationsDir: migrationsDir,
	}
}
