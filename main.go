package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"puncakGO/internal/auth"
	"puncakGO/internal/config"
	"puncakGO/internal/database"
	"puncakGO/internal/handlers"
)

const version = "1.0.0-tahap1"

func run(args []string) error {
	if len(args) == 0 {
		args = []string{"serve"}
	}

	cfg := config.Load()

	switch args[0] {
	case "serve":
		if len(args) > 1 {
			cfg.Address = args[1]
		}
		return serve(cfg)
	case "migrate":
		return runMigrate(cfg, false)
	case "seed":
		return runMigrate(cfg, true)
	case "version", "--version", "-v":
		fmt.Println("PuncakGo", version)
		return nil
	case "help", "--help", "-h":
		printHelp()
		return nil
	default:
		return fmt.Errorf("perintah tidak dikenal: %s (gunakan help)", args[0])
	}
}

func runMigrate(cfg config.Config, withSeed bool) error {
	store, err := database.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := store.Migrate(ctx, cfg.MigrationsDir); err != nil {
		return err
	}
	if withSeed {
		if err := store.Seed(ctx); err != nil {
			return err
		}
	}

	counts, err := store.TableCounts(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Database siap (%s):\n", cfg.DBPath)
	for _, tbl := range []string{"destination_info", "facilities", "bookings", "reviews", "users"} {
		fmt.Printf("  - %-18s: %d baris\n", tbl, counts[tbl])
	}
	return nil
}

func serve(cfg config.Config) error {
	store, err := database.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := store.Migrate(ctx, cfg.MigrationsDir); err != nil {
		return fmt.Errorf("migrasi otomatis gagal: %w", err)
	}
	if err := store.Seed(ctx); err != nil {
		return fmt.Errorf("seed otomatis gagal: %w", err)
	}

	authMgr := auth.NewManager(cfg.SessionSecret)
	app, err := handlers.New(store, authMgr, "web/templates", "web/static", version)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              cfg.Address,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("PuncakGo %s aktif di http://%s (DB: %s)", version, cfg.Address, cfg.DBPath)
	return httpServer.ListenAndServe()
}

func printHelp() {
	fmt.Println("PuncakGo — Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu")
	fmt.Println()
	fmt.Println("Perintah:")
	fmt.Println("  go run .                      Jalankan migrasi, seed, dan server HTTP")
	fmt.Println("  go run . serve [address]      Jalankan server HTTP (default 127.0.0.1:8080)")
	fmt.Println("  go run . migrate              Jalankan migrasi skema SQLite")
	fmt.Println("  go run . seed                 Jalankan migrasi dan isi seed data awal")
	fmt.Println("  go run . version              Tampilkan versi aplikasi")
}

func main() {
	if err := run(os.Args[1:]); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
