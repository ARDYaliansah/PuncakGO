package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"puncakGO/internal/config"
	"puncakGO/internal/database"
)

func main() {
	cfg := config.Load()

	store, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("gagal membuka database: %v", err)
	}
	defer store.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := store.Migrate(ctx, cfg.MigrationsDir); err != nil {
		log.Fatalf("gagal menjalankan migrasi: %v", err)
	}
	if err := store.Seed(ctx); err != nil {
		log.Fatalf("gagal menjalankan seed data: %v", err)
	}

	counts, err := store.TableCounts(ctx)
	if err != nil {
		log.Fatalf("gagal memeriksa ringkasan tabel: %v", err)
	}

	fmt.Printf("Migrasi & seed database berhasil di %s\n", cfg.DBPath)
	for _, tbl := range []string{"destination_info", "facilities", "bookings", "reviews", "users"} {
		fmt.Printf("  - %-18s: %d baris\n", tbl, counts[tbl])
	}
}
