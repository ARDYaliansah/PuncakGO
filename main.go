package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"puncakGO/internal/auth"
	"puncakGO/internal/config"
	"puncakGO/internal/database"
	"puncakGO/internal/handlers"
)

const version = "1.0.0"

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
	case "backup":
		target := ""
		if len(args) > 1 {
			target = args[1]
		}
		return runBackup(cfg, target)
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

func runBackup(cfg config.Config, outPath string) error {
	store, err := database.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	if outPath == "" {
		outPath = filepath.Join("data", "backups", fmt.Sprintf("puncakgo-%s.db", time.Now().Format("20060102-150405")))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := store.BackupTo(ctx, outPath); err != nil {
		return err
	}
	fmt.Printf("Backup database berhasil dibuat: %s\n", outPath)
	return nil
}

func serve(cfg config.Config) error {
	if cfg.IsProduction() && (cfg.IsDefaultSecret() || len(cfg.SessionSecret) < 16) {
		return errors.New("APP_ENV=production mewajibkan SESSION_SECRET minimal 16 karakter dan bukan nilai bawaan pengembangan")
	}
	if cfg.IsDefaultSecret() {
		log.Println("PERINGATAN: Menggunakan SESSION_SECRET bawaan pengembangan. Set SESSION_SECRET sebelum deploy produksi.")
	}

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
	if err := store.SyncSeededAccountsFromEnv(ctx, cfg.AdminEmail, cfg.AdminPassword, cfg.PokdarwisEmail, cfg.PokdarwisPassword); err != nil {
		return fmt.Errorf("sinkronisasi akun admin gagal: %w", err)
	}

	authMgr := auth.NewManager(cfg.SessionSecret, cfg.CookieSecure)
	app, err := handlers.New(store, authMgr, "web/templates", "web/static", version)
	if err != nil {
		return err
	}

	if dataDir := filepath.Dir(cfg.DBPath); dataDir != "" && dataDir != "." && cfg.DBPath != ":memory:" {
		app.UploadsDir = filepath.Join(dataDir, "uploads")
	}

	httpServer := &http.Server{
		Addr:              cfg.Address,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("PuncakGo %s [%s] aktif di http://%s (DB: %s, Uploads: %s)", version, cfg.AppEnv, cfg.Address, cfg.DBPath, app.UploadsDir)
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-sigCtx.Done():
		log.Println("Menerima sinyal henti, menutup server dengan aman...")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("gagal mematikan server dengan aman: %w", err)
		}
		return nil
	}
}

func printHelp() {
	fmt.Println("PuncakGo — Sistem Informasi dan Reservasi Wisata Desa Puncak Ratu")
	fmt.Println()
	fmt.Println("Perintah:")
	fmt.Println("  go run .                      Jalankan migrasi, seed, dan server HTTP")
	fmt.Println("  go run . serve [address]      Jalankan server HTTP (default 127.0.0.1:8080)")
	fmt.Println("  go run . migrate              Jalankan migrasi skema SQLite")
	fmt.Println("  go run . seed                 Jalankan migrasi dan isi seed data awal")
	fmt.Println("  go run . backup [file.db]     Buat backup konsisten database SQLite")
	fmt.Println("  go run . version              Tampilkan versi aplikasi")
}

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
