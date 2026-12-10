package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"puncakGO/internal/models"

	_ "modernc.org/sqlite"
)

// Store membungkus koneksi SQLite beserta query domain PuncakGo.
type Store struct {
	DB *sql.DB
}

// Open membuka koneksi SQLite, memastikan direktori database tersedia, dan mengaktifkan WAL + Foreign Keys.
func Open(dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("buat direktori database %s: %w", dir, err)
			}
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("buka koneksi sqlite: %w", err)
	}

	// SQLite bekerja optimal dengan satu koneksi tulis yang terkontrol.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("terapkan pragma %q: %w", pragma, err)
		}
	}

	return &Store{DB: db}, nil
}

// Close menutup koneksi database.
func (s *Store) Close() error {
	if s == nil || s.DB == nil {
		return nil
	}
	return s.DB.Close()
}

// Migrate menjalankan seluruh file SQL di direktori migrasi secara berurutan dan idempoten.
func (s *Store) Migrate(ctx context.Context, migrationsDir string) error {
	if _, err := s.DB.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`); err != nil {
		return fmt.Errorf("buat tabel schema_migrations: %w", err)
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("baca direktori migrasi %s: %w", migrationsDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	for _, fileName := range files {
		var alreadyApplied int
		err := s.DB.QueryRowContext(
			ctx,
			`SELECT COUNT(1) FROM schema_migrations WHERE version = ?`,
			fileName,
		).Scan(&alreadyApplied)
		if err != nil {
			return fmt.Errorf("periksa status migrasi %s: %w", fileName, err)
		}
		if alreadyApplied > 0 {
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, fileName))
		if err != nil {
			return fmt.Errorf("baca file migrasi %s: %w", fileName, err)
		}

		tx, err := s.DB.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("mulai transaksi migrasi %s: %w", fileName, err)
		}

		if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("eksekusi migrasi %s: %w", fileName, err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO schema_migrations (version) VALUES (?)`,
			fileName,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("catat versi migrasi %s: %w", fileName, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migrasi %s: %w", fileName, err)
		}
	}

	return nil
}

// GetDestinationInfo mengambil profil utama Wisata Desa Puncak Ratu.
func (s *Store) GetDestinationInfo(ctx context.Context) (*models.DestinationInfo, error) {
	row := s.DB.QueryRowContext(ctx, `
		SELECT id, nama_wisata, tagline, deskripsi, alamat,
		       harga_tiket_reguler, harga_tiket_paket, keterangan_paket,
		       jam_operasional, latitude, longitude, google_maps_url,
		       whatsapp_number, whatsapp_display, qris_merchant_name,
		       qris_image_url, ewallet_info, instagram_handle, tiktok_handle,
		       updated_at
		FROM destination_info
		ORDER BY id ASC
		LIMIT 1
	`)

	var info models.DestinationInfo
	var updatedRaw string
	if err := row.Scan(
		&info.ID,
		&info.NamaWisata,
		&info.Tagline,
		&info.Deskripsi,
		&info.Alamat,
		&info.HargaTiketReguler,
		&info.HargaTiketPaket,
		&info.KeteranganPaket,
		&info.JamOperasional,
		&info.Latitude,
		&info.Longitude,
		&info.GoogleMapsURL,
		&info.WhatsAppNumber,
		&info.WhatsAppDisplay,
		&info.QRISMerchantName,
		&info.QRISImageURL,
		&info.EWalletInfoRaw,
		&info.InstagramHandle,
		&info.TikTokHandle,
		&updatedRaw,
	); err != nil {
		return nil, err
	}

	info.UpdatedAt = parseSQLiteTime(updatedRaw)
	if info.EWalletInfoRaw != "" {
		_ = json.Unmarshal([]byte(info.EWalletInfoRaw), &info.EWalletAccounts)
	}
	return &info, nil
}

// ListFacilities mengambil seluruh fasilitas, daya tarik, kuliner, dan produk UMKM.
func (s *Store) ListFacilities(ctx context.Context) ([]models.Facility, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, nama, kategori, deskripsi, harga_mulai, jam_layanan,
		       ikon, gambar_url, is_tersedia, urutan, created_at, updated_at
		FROM facilities
		WHERE is_tersedia = 1
		ORDER BY urutan ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Facility
	for rows.Next() {
		var f models.Facility
		var kategori string
		var tersedia int
		var createdRaw, updatedRaw string
		if err := rows.Scan(
			&f.ID, &f.Nama, &kategori, &f.Deskripsi, &f.HargaMulai,
			&f.JamLayanan, &f.Ikon, &f.GambarURL, &tersedia, &f.Urutan,
			&createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		f.Kategori = models.FacilityCategory(kategori)
		f.IsTersedia = tersedia == 1
		f.CreatedAt = parseSQLiteTime(createdRaw)
		f.UpdatedAt = parseSQLiteTime(updatedRaw)
		items = append(items, f)
	}
	return items, rows.Err()
}

// ListReviews mengambil ulasan pelanggan yang dipublikasikan.
func (s *Store) ListReviews(ctx context.Context, limit int) ([]models.Review, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, nama_wisatawan, rating, komentar, tanggal_kunjungan, is_published, created_at
		FROM reviews
		WHERE is_published = 1
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Review
	for rows.Next() {
		var r models.Review
		var published int
		var createdRaw string
		if err := rows.Scan(
			&r.ID, &r.NamaWisatawan, &r.Rating, &r.Komentar,
			&r.TanggalKunjungan, &published, &createdRaw,
		); err != nil {
			return nil, err
		}
		r.IsPublished = published == 1
		r.CreatedAt = parseSQLiteTime(createdRaw)
		items = append(items, r)
	}
	return items, rows.Err()
}

// ListBookings mengambil daftar pemesanan untuk pengelola berwenang (NFR-04).
func (s *Store) ListBookings(ctx context.Context) ([]models.Booking, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, kode_booking, nama_lengkap, email, nomor_telepon,
		       jenis_tiket, tanggal_kunjungan, jumlah_tiket, total_harga,
		       metode_pembayaran, status_pembayaran, bukti_pembayaran_url,
		       catatan, verified_by, created_at, updated_at
		FROM bookings
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Booking
	for rows.Next() {
		var b models.Booking
		var status string
		var verifiedBy sql.NullInt64
		var createdRaw, updatedRaw string
		if err := rows.Scan(
			&b.ID, &b.KodeBooking, &b.NamaLengkap, &b.Email, &b.NomorTelepon,
			&b.JenisTiket, &b.TanggalKunjungan, &b.JumlahTiket, &b.TotalHarga,
			&b.MetodePembayaran, &status, &b.BuktiPembayaranURL,
			&b.Catatan, &verifiedBy, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		b.StatusPembayaran = models.BookingStatus(status)
		if verifiedBy.Valid {
			v := verifiedBy.Int64
			b.VerifiedBy = &v
		}
		b.CreatedAt = parseSQLiteTime(createdRaw)
		b.UpdatedAt = parseSQLiteTime(updatedRaw)
		items = append(items, b)
	}
	return items, rows.Err()
}

// FindUserByIdentifier mencari pengguna pengelola/pokdarwis berdasarkan email atau username.
func (s *Store) FindUserByIdentifier(ctx context.Context, identifier string) (*models.User, error) {
	row := s.DB.QueryRowContext(ctx, `
		SELECT id, nama_lengkap, email, username, password_hash, role, jabatan, is_active, created_at, updated_at
		FROM users
		WHERE (LOWER(email) = LOWER(?) OR LOWER(username) = LOWER(?))
		  AND is_active = 1
		LIMIT 1
	`, strings.TrimSpace(identifier), strings.TrimSpace(identifier))

	var u models.User
	var role string
	var active int
	var createdRaw, updatedRaw string
	if err := row.Scan(
		&u.ID, &u.NamaLengkap, &u.Email, &u.Username, &u.PasswordHash,
		&role, &u.Jabatan, &active, &createdRaw, &updatedRaw,
	); err != nil {
		return nil, err
	}
	u.Role = models.Role(role)
	u.IsActive = active == 1
	u.CreatedAt = parseSQLiteTime(createdRaw)
	u.UpdatedAt = parseSQLiteTime(updatedRaw)
	return &u, nil
}

// TableCounts mengembalikan jumlah baris pada kelima tabel inti untuk ringkasan verifikasi.
func (s *Store) TableCounts(ctx context.Context) (map[string]int, error) {
	tables := []string{"destination_info", "facilities", "bookings", "reviews", "users"}
	counts := make(map[string]int, len(tables))
	for _, tbl := range tables {
		var count int
		if err := s.DB.QueryRowContext(ctx, "SELECT COUNT(1) FROM "+tbl).Scan(&count); err != nil {
			return nil, fmt.Errorf("hitung tabel %s: %w", tbl, err)
		}
		counts[tbl] = count
	}
	return counts, nil
}

func parseSQLiteTime(raw string) time.Time {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t
		}
	}
	return time.Time{}
}
