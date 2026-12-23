package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"puncakGO/internal/auth"
	"puncakGO/internal/models"
)

// BookingFilter menyimpan parameter pencarian dan penyaringan daftar pemesanan admin (FR-11).
type BookingFilter struct {
	Query  string
	Status string
	Date   string
}

// BookingStats menyimpan ringkasan statistik dasbor pemesanan pengelola (FR-11).
type BookingStats struct {
	TotalPesanan       int
	MenungguBayar      int
	MenungguVerifikasi int
	PembayaranGagal    int
	Terkonfirmasi      int
	Selesai            int
	Dibatalkan         int
	TotalPengunjung    int
	TotalPendapatan    int
}

// GetBookingStats menghitung statistik pemesanan dan pengunjung secara real-time.
func (s *Store) GetBookingStats(ctx context.Context) (BookingStats, error) {
	var st BookingStats
	err := s.DB.QueryRowContext(ctx, `
		SELECT
			COUNT(1),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'MENUNGGU_BAYAR' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'MENUNGGU_VERIFIKASI' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'PEMBAYARAN_GAGAL' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'TERKONFIRMASI' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'SELESAI' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'DIBATALKAN' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran NOT IN ('DIBATALKAN', 'PEMBAYARAN_GAGAL') THEN jumlah_tiket ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran IN ('TERKONFIRMASI', 'SELESAI') THEN total_harga ELSE 0 END), 0)
		FROM bookings
	`).Scan(
		&st.TotalPesanan,
		&st.MenungguBayar,
		&st.MenungguVerifikasi,
		&st.PembayaranGagal,
		&st.Terkonfirmasi,
		&st.Selesai,
		&st.Dibatalkan,
		&st.TotalPengunjung,
		&st.TotalPendapatan,
	)
	return st, err
}

func buildBookingFilterWhere(filter BookingFilter) (string, []any) {
	var clauses []string
	var args []any

	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		clauses = append(clauses, `(LOWER(kode_booking) LIKE ? OR LOWER(kode_transaksi) LIKE ? OR LOWER(nama_lengkap) LIKE ? OR LOWER(nomor_telepon) LIKE ? OR LOWER(email) LIKE ?)`)
		args = append(args, like, like, like, like, like)
	}
	if status := strings.ToUpper(strings.TrimSpace(filter.Status)); status != "" && status != "ALL" {
		clauses = append(clauses, `status_pembayaran = ?`)
		args = append(args, status)
	}
	if date := strings.TrimSpace(filter.Date); date != "" {
		clauses = append(clauses, `tanggal_kunjungan = ?`)
		args = append(args, date)
	}

	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListBookingsFiltered mengambil daftar pemesanan dengan pencarian kode/nama/telepon dan filter tanggal/status.
func (s *Store) ListBookingsFiltered(ctx context.Context, filter BookingFilter) ([]models.Booking, error) {
	whereClause, args := buildBookingFilterWhere(filter)
	query := `SELECT ` + bookingSelectColumns + ` FROM bookings` + whereClause + ` ORDER BY created_at DESC, id DESC`

	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("filter bookings: %w", err)
	}
	defer rows.Close()

	var items []models.Booking
	for rows.Next() {
		b, scanErr := scanBookingRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, *b)
	}
	return items, rows.Err()
}

// ListBookingsPaged mengambil halaman daftar pemesanan/pembayaran dengan paginasi (Figma 11).
func (s *Store) ListBookingsPaged(ctx context.Context, filter BookingFilter, page, pageSize int) ([]models.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	whereClause, args := buildBookingFilterWhere(filter)
	var total int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(1) FROM bookings`+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung bookings: %w", err)
	}

	offset := (page - 1) * pageSize
	pagedArgs := append(append([]any{}, args...), pageSize, offset)
	query := `SELECT ` + bookingSelectColumns + ` FROM bookings` + whereClause + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`

	rows, err := s.DB.QueryContext(ctx, query, pagedArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("paginasi bookings: %w", err)
	}
	defer rows.Close()

	var items []models.Booking
	for rows.Next() {
		b, scanErr := scanBookingRow(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, *b)
	}
	return items, total, rows.Err()
}

// UpdateBookingStatus mengubah status pemesanan oleh Pengelola Wisata / Pokdarwis (FR-11, Figma 13).
func (s *Store) UpdateBookingStatus(ctx context.Context, code string, nextStatus models.BookingStatus, verifiedBy int64, note ...string) (*models.Booking, error) {
	paymentNote := ""
	if len(note) > 0 {
		paymentNote = strings.TrimSpace(note[0])
	}

	res, err := s.DB.ExecContext(ctx, `
		UPDATE bookings
		SET status_pembayaran = ?,
		    verified_by = ?,
		    catatan_pembayaran = CASE WHEN ? != '' THEN ? ELSE catatan_pembayaran END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE UPPER(kode_booking) = UPPER(?)
	`, string(nextStatus), verifiedBy, paymentNote, paymentNote, strings.TrimSpace(code))
	if err != nil {
		return nil, fmt.Errorf("perbarui status booking %s: %w", code, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, fmt.Errorf("kode booking %s tidak ditemukan", code)
	}
	return s.GetBookingByCode(ctx, code)
}

// UpdateDestinationInfo memperbarui profil wisata, harga tiket, WA, lokasi, dan QRIS/e-wallet (FR-12).
func (s *Store) UpdateDestinationInfo(ctx context.Context, info *models.DestinationInfo) error {
	ewalletJSON, err := json.Marshal(info.EWalletAccounts)
	if err != nil {
		return fmt.Errorf("encode ewallet_accounts: %w", err)
	}

	_, err = s.DB.ExecContext(ctx, `
		UPDATE destination_info
		SET nama_wisata = ?,
		    tagline = ?,
		    deskripsi = ?,
		    alamat = ?,
		    harga_tiket_reguler = ?,
		    harga_tiket_paket = ?,
		    keterangan_paket = ?,
		    jam_operasional = ?,
		    latitude = ?,
		    longitude = ?,
		    google_maps_url = ?,
		    whatsapp_number = ?,
		    whatsapp_display = ?,
		    qris_merchant_name = ?,
		    ewallet_info = ?,
		    instagram_handle = ?,
		    tiktok_handle = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = (SELECT id FROM destination_info ORDER BY id ASC LIMIT 1)
	`,
		info.NamaWisata,
		info.Tagline,
		info.Deskripsi,
		info.Alamat,
		info.HargaTiketReguler,
		info.HargaTiketPaket,
		info.KeteranganPaket,
		info.JamOperasional,
		info.Latitude,
		info.Longitude,
		info.GoogleMapsURL,
		info.WhatsAppNumber,
		info.WhatsAppDisplay,
		info.QRISMerchantName,
		string(ewalletJSON),
		info.InstagramHandle,
		info.TikTokHandle,
	)
	if err != nil {
		return fmt.Errorf("perbarui destination_info: %w", err)
	}
	return nil
}

// ListAllFacilitiesAdmin mengambil seluruh fasilitas termasuk yang sedang nonaktif untuk manajemen admin (FR-12).
func (s *Store) ListAllFacilitiesAdmin(ctx context.Context) ([]models.Facility, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, nama, kategori, deskripsi, harga_mulai, jam_layanan,
		       ikon, gambar_url, is_tersedia, urutan, created_at, updated_at
		FROM facilities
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

// CreateFacility menambahkan fasilitas, daya tarik, kuliner, atau produk UMKM baru (FR-12).
func (s *Store) CreateFacility(ctx context.Context, f *models.Facility) (*models.Facility, error) {
	tersedia := 0
	if f.IsTersedia {
		tersedia = 1
	}
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO facilities (nama, kategori, deskripsi, harga_mulai, jam_layanan, ikon, is_tersedia, urutan)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, f.Nama, string(f.Kategori), f.Deskripsi, f.HargaMulai, f.JamLayanan, f.Ikon, tersedia, f.Urutan)
	if err != nil {
		return nil, fmt.Errorf("tambah fasilitas: %w", err)
	}
	if id, err := res.LastInsertId(); err == nil {
		f.ID = id
	}
	return f, nil
}

// UpdateFacility memperbarui data fasilitas/UMKM yang sudah ada (FR-12).
func (s *Store) UpdateFacility(ctx context.Context, f *models.Facility) error {
	tersedia := 0
	if f.IsTersedia {
		tersedia = 1
	}
	res, err := s.DB.ExecContext(ctx, `
		UPDATE facilities
		SET nama = ?,
		    kategori = ?,
		    deskripsi = ?,
		    harga_mulai = ?,
		    jam_layanan = ?,
		    is_tersedia = ?,
		    urutan = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, f.Nama, string(f.Kategori), f.Deskripsi, f.HargaMulai, f.JamLayanan, tersedia, f.Urutan, f.ID)
	if err != nil {
		return fmt.Errorf("perbarui fasilitas #%d: %w", f.ID, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("fasilitas #%d tidak ditemukan", f.ID)
	}
	return nil
}

// DeleteFacility menghapus fasilitas/UMKM berdasarkan ID (FR-12).
func (s *Store) DeleteFacility(ctx context.Context, id int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM facilities WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("hapus fasilitas #%d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("fasilitas #%d tidak ditemukan", id)
	}
	return nil
}

// ListVisitorsSummary mengagregasi data pengunjung dari tabel pemesanan (Figma 13.2).
func (s *Store) ListVisitorsSummary(ctx context.Context, query string) ([]models.VisitorSummary, error) {
	var args []any
	where := ""
	if q := strings.TrimSpace(query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		where = ` WHERE LOWER(nama_lengkap) LIKE ? OR LOWER(email) LIKE ? OR LOWER(nomor_telepon) LIKE ?`
		args = append(args, like, like, like)
	}

	rows, err := s.DB.QueryContext(ctx, `
		SELECT
			MAX(nama_lengkap),
			LOWER(email),
			MAX(nomor_telepon),
			COUNT(1),
			COALESCE(SUM(CASE WHEN status_pembayaran NOT IN ('DIBATALKAN', 'PEMBAYARAN_GAGAL') THEN jumlah_tiket ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran IN ('TERKONFIRMASI', 'SELESAI') THEN total_harga ELSE 0 END), 0),
			MAX(tanggal_kunjungan),
			MAX(status_pembayaran)
		FROM bookings`+where+`
		GROUP BY LOWER(email)
		ORDER BY MAX(tanggal_kunjungan) DESC, MAX(id) DESC
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("agregasi pengunjung: %w", err)
	}
	defer rows.Close()

	var list []models.VisitorSummary
	for rows.Next() {
		var v models.VisitorSummary
		if err := rows.Scan(
			&v.NamaLengkap, &v.Email, &v.NomorTelepon,
			&v.TotalPesanan, &v.TotalTiket, &v.TotalBelanja,
			&v.KunjunganTerakhir, &v.StatusTerakhir,
		); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

// ListAllReviewsAdmin memuat seluruh ulasan (terpublikasi dan tersembunyi) untuk moderasi pengelola (Figma 13.2).
func (s *Store) ListAllReviewsAdmin(ctx context.Context) ([]models.Review, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, nama_wisatawan, rating, komentar, tanggal_kunjungan, is_published, created_at
		FROM reviews
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("muat ulasan admin: %w", err)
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

// SetReviewPublished mengubah status tayang ulasan wisatawan (moderasi pengelola).
func (s *Store) SetReviewPublished(ctx context.Context, id int64, published bool) error {
	val := 0
	if published {
		val = 1
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE reviews SET is_published = ? WHERE id = ?`, val, id)
	if err != nil {
		return fmt.Errorf("ubah publikasi ulasan #%d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("ulasan #%d tidak ditemukan", id)
	}
	return nil
}

// DeleteReview menghapus ulasan pengunjung dari database (dengan konfirmasi modal danger).
func (s *Store) DeleteReview(ctx context.Context, id int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM reviews WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("hapus ulasan #%d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("ulasan #%d tidak ditemukan", id)
	}
	return nil
}

// ListUsersAdmin memuat daftar akun Pengelola Wisata dan Pokdarwis (tanpa hash password).
func (s *Store) ListUsersAdmin(ctx context.Context) ([]models.User, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, nama_lengkap, email, username, role, jabatan, is_active, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("muat daftar pengguna admin: %w", err)
	}
	defer rows.Close()

	var items []models.User
	for rows.Next() {
		var u models.User
		var role string
		var active int
		var createdRaw, updatedRaw string
		if err := rows.Scan(
			&u.ID, &u.NamaLengkap, &u.Email, &u.Username,
			&role, &u.Jabatan, &active, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		u.Role = models.Role(role)
		u.IsActive = active == 1
		u.CreatedAt = parseSQLiteTime(createdRaw)
		u.UpdatedAt = parseSQLiteTime(updatedRaw)
		items = append(items, u)
	}
	return items, rows.Err()
}

// UpdateDestinationQRISImage memperbarui path gambar QRIS resmi pada destination_info.
func (s *Store) UpdateDestinationQRISImage(ctx context.Context, qrisImageURL string) error {
	_, err := s.DB.ExecContext(ctx, `
		UPDATE destination_info
		SET qris_image_url = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = (SELECT id FROM destination_info ORDER BY id ASC LIMIT 1)
	`, strings.TrimSpace(qrisImageURL))
	if err != nil {
		return fmt.Errorf("perbarui gambar QRIS: %w", err)
	}
	return nil
}

// FindUserByID mengambil data pengguna berdasarkan ID untuk verifikasi perubahan kata sandi.
func (s *Store) FindUserByID(ctx context.Context, id int64) (*models.User, error) {
	row := s.DB.QueryRowContext(ctx, `
		SELECT id, nama_lengkap, email, username, password_hash, role, jabatan, is_active, created_at, updated_at
		FROM users
		WHERE id = ? AND is_active = 1
		LIMIT 1
	`, id)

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

// UpdateUserPassword memperbarui hash kata sandi bcrypt untuk akun pengelola/pokdarwis.
func (s *Store) UpdateUserPassword(ctx context.Context, id int64, passwordHash string) error {
	res, err := s.DB.ExecContext(ctx, `
		UPDATE users
		SET password_hash = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND is_active = 1
	`, passwordHash, id)
	if err != nil {
		return fmt.Errorf("perbarui kata sandi pengguna #%d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("pengguna #%d tidak ditemukan atau nonaktif", id)
	}
	return nil
}

// UpdateUserEmail memperbarui alamat email masuk akun pengelola/pokdarwis aktif.
func (s *Store) UpdateUserEmail(ctx context.Context, id int64, rawEmail string) error {
	trimmed := strings.TrimSpace(rawEmail)
	parsed, err := mail.ParseAddress(trimmed)
	if err != nil || !strings.EqualFold(parsed.Address, trimmed) || !strings.Contains(parsed.Address, "@") {
		return errors.New("format email tidak valid")
	}
	normalized := strings.ToLower(strings.TrimSpace(parsed.Address))

	var dup int
	if err := s.DB.QueryRowContext(ctx, `
		SELECT COUNT(1) FROM users WHERE LOWER(email) = LOWER(?) AND id != ?
	`, normalized, id).Scan(&dup); err != nil {
		return fmt.Errorf("cek duplikasi email: %w", err)
	}
	if dup > 0 {
		return errors.New("alamat email sudah digunakan oleh akun lain")
	}

	res, err := s.DB.ExecContext(ctx, `
		UPDATE users
		SET email = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND is_active = 1
	`, normalized, id)
	if err != nil {
		return fmt.Errorf("perbarui email pengguna #%d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("pengguna #%d tidak ditemukan atau nonaktif", id)
	}
	return nil
}

func (s *Store) syncSeededAccountFromEnv(
	ctx context.Context,
	username, defaultEmail, defaultPassword, targetEmail, targetPassword, envPrefix string,
) error {
	emailTrimmed := strings.ToLower(strings.TrimSpace(targetEmail))
	if emailTrimmed == "" && targetPassword == "" {
		return nil
	}

	user, err := s.FindUserByIdentifier(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("muat akun %s: %w", username, err)
	}

	if emailTrimmed != "" && strings.EqualFold(user.Email, defaultEmail) && !strings.EqualFold(user.Email, emailTrimmed) {
		if err := s.UpdateUserEmail(ctx, user.ID, emailTrimmed); err != nil {
			return fmt.Errorf("sinkronkan %s_EMAIL: %w", envPrefix, err)
		}
	}

	if targetPassword != "" && auth.VerifyPassword(user.PasswordHash, defaultPassword) {
		if len([]rune(targetPassword)) < 8 {
			return fmt.Errorf("%s_PASSWORD minimal 8 karakter", envPrefix)
		}
		hash, err := auth.HashPassword(targetPassword)
		if err != nil {
			return fmt.Errorf("hash %s_PASSWORD: %w", envPrefix, err)
		}
		if err := s.UpdateUserPassword(ctx, user.ID, hash); err != nil {
			return fmt.Errorf("sinkronkan %s_PASSWORD: %w", envPrefix, err)
		}
	}

	return nil
}

// SyncPrimaryAdminFromEnv menyinkronkan email/kata sandi awal akun pengelola dari environment
// hanya jika akun tersebut masih memakai kredensial seed bawaan, agar perubahan manual tetap aman.
func (s *Store) SyncPrimaryAdminFromEnv(ctx context.Context, adminEmail, adminPassword string) error {
	return s.syncSeededAccountFromEnv(
		ctx,
		"pengelola",
		"pengelola@puncakratu.id",
		"PuncakRatu#2026",
		adminEmail,
		adminPassword,
		"ADMIN",
	)
}

// SyncSeededAccountsFromEnv menyinkronkan kredensial akun bawaan Pengelola dan Pokdarwis dari environment
// hanya jika masing-masing akun masih memakai nilai seed awal.
func (s *Store) SyncSeededAccountsFromEnv(ctx context.Context, adminEmail, adminPassword, pokdarwisEmail, pokdarwisPassword string) error {
	accounts := []struct {
		username    string
		defaultMail string
		defaultPass string
		targetMail  string
		targetPass  string
		envPrefix   string
	}{
		{"pengelola", "pengelola@puncakratu.id", "PuncakRatu#2026", adminEmail, adminPassword, "ADMIN"},
		{"pokdarwis", "pokdarwis@puncakratu.id", "Pokdarwis#2026", pokdarwisEmail, pokdarwisPassword, "POKDARWIS"},
	}

	for _, acc := range accounts {
		if err := s.syncSeededAccountFromEnv(
			ctx,
			acc.username,
			acc.defaultMail,
			acc.defaultPass,
			acc.targetMail,
			acc.targetPass,
			acc.envPrefix,
		); err != nil {
			return err
		}
	}
	return nil
}
