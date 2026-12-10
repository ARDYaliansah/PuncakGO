package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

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
			COALESCE(SUM(CASE WHEN status_pembayaran = 'TERKONFIRMASI' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'SELESAI' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran = 'DIBATALKAN' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran != 'DIBATALKAN' THEN jumlah_tiket ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status_pembayaran IN ('TERKONFIRMASI', 'SELESAI') THEN total_harga ELSE 0 END), 0)
		FROM bookings
	`).Scan(
		&st.TotalPesanan,
		&st.MenungguBayar,
		&st.MenungguVerifikasi,
		&st.Terkonfirmasi,
		&st.Selesai,
		&st.Dibatalkan,
		&st.TotalPengunjung,
		&st.TotalPendapatan,
	)
	return st, err
}

// ListBookingsFiltered mengambil daftar pemesanan dengan pencarian kode/nama/telepon dan filter tanggal/status.
func (s *Store) ListBookingsFiltered(ctx context.Context, filter BookingFilter) ([]models.Booking, error) {
	var clauses []string
	var args []any

	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		clauses = append(clauses, `(LOWER(kode_booking) LIKE ? OR LOWER(nama_lengkap) LIKE ? OR LOWER(nomor_telepon) LIKE ? OR LOWER(email) LIKE ?)`)
		args = append(args, like, like, like, like)
	}
	if status := strings.ToUpper(strings.TrimSpace(filter.Status)); status != "" && status != "ALL" {
		clauses = append(clauses, `status_pembayaran = ?`)
		args = append(args, status)
	}
	if date := strings.TrimSpace(filter.Date); date != "" {
		clauses = append(clauses, `tanggal_kunjungan = ?`)
		args = append(args, date)
	}

	query := `
		SELECT id, kode_booking, nama_lengkap, email, nomor_telepon,
		       jenis_tiket, tanggal_kunjungan, jumlah_tiket, total_harga,
		       metode_pembayaran, status_pembayaran, bukti_pembayaran_url,
		       catatan, verified_by, created_at, updated_at
		FROM bookings
	`
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY created_at DESC, id DESC"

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

// UpdateBookingStatus mengubah status pemesanan oleh Pengelola Wisata / Pokdarwis (FR-11).
func (s *Store) UpdateBookingStatus(ctx context.Context, code string, nextStatus models.BookingStatus, verifiedBy int64) (*models.Booking, error) {
	res, err := s.DB.ExecContext(ctx, `
		UPDATE bookings
		SET status_pembayaran = ?,
		    verified_by = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE UPPER(kode_booking) = UPPER(?)
	`, string(nextStatus), verifiedBy, strings.TrimSpace(code))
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
