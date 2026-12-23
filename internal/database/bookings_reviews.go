package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"math/big"
	"strings"
	"time"

	"puncakGO/internal/models"
)

const bookingSelectColumns = `id, kode_booking, kode_transaksi, nama_lengkap, email, nomor_telepon,
       jenis_tiket, tanggal_kunjungan, jumlah_tiket, total_harga,
       metode_pembayaran, status_pembayaran, bukti_pembayaran_url,
       catatan, catatan_pembayaran, verified_by, created_at, updated_at`

const bookingCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// GenerateUniqueBookingCode membuat kode booking unik berformat PR-YYYYXXXX (misal PR-2026A7K9).
func (s *Store) GenerateUniqueBookingCode(ctx context.Context, now time.Time) (string, error) {
	prefix := fmt.Sprintf("PR-%d", now.Year())
	for range 15 {
		suffix, err := randomAlphanumeric(4)
		if err != nil {
			return "", fmt.Errorf("buat kode booking acak: %w", err)
		}
		candidate := prefix + suffix

		var exists int
		if err := s.DB.QueryRowContext(
			ctx,
			`SELECT COUNT(1) FROM bookings WHERE kode_booking = ?`,
			candidate,
		).Scan(&exists); err != nil {
			return "", fmt.Errorf("cek keunikan kode booking: %w", err)
		}
		if exists == 0 {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("gagal menghasilkan kode booking unik setelah beberapa percobaan")
}

func randomAlphanumeric(length int) (string, error) {
	var b strings.Builder
	b.Grow(length)
	max := big.NewInt(int64(len(bookingCodeAlphabet)))
	for range length {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(bookingCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// CreateBooking menyimpan reservasi baru dengan status awal MENUNGGU_BAYAR (FR-05, FR-06).
func (s *Store) CreateBooking(ctx context.Context, input *models.Booking) (*models.Booking, error) {
	if input.KodeBooking == "" {
		code, err := s.GenerateUniqueBookingCode(ctx, time.Now())
		if err != nil {
			return nil, err
		}
		input.KodeBooking = code
	}
	if input.KodeTransaksi == "" {
		input.KodeTransaksi = "TRX-" + strings.TrimPrefix(input.KodeBooking, "PR-")
	}
	if input.StatusPembayaran == "" {
		input.StatusPembayaran = models.StatusMenungguBayar
	}
	if input.JenisTiket == "" {
		input.JenisTiket = "REGULER"
	}
	if input.MetodePembayaran == "" {
		input.MetodePembayaran = "QRIS"
	}

	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO bookings (
			kode_booking, kode_transaksi, nama_lengkap, email, nomor_telepon,
			jenis_tiket, tanggal_kunjungan, jumlah_tiket, total_harga,
			metode_pembayaran, status_pembayaran, bukti_pembayaran_url, catatan, catatan_pembayaran
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		input.KodeBooking,
		input.KodeTransaksi,
		input.NamaLengkap,
		input.Email,
		input.NomorTelepon,
		input.JenisTiket,
		input.TanggalKunjungan,
		input.JumlahTiket,
		input.TotalHarga,
		input.MetodePembayaran,
		string(input.StatusPembayaran),
		input.BuktiPembayaranURL,
		input.Catatan,
		input.CatatanPembayaran,
	)
	if err != nil {
		return nil, fmt.Errorf("simpan booking: %w", err)
	}

	id, err := res.LastInsertId()
	if err == nil {
		input.ID = id
	}
	return s.GetBookingByCode(ctx, input.KodeBooking)
}

// GetBookingByCode mengambil detail pemesanan berdasarkan kode booking unik.
func (s *Store) GetBookingByCode(ctx context.Context, code string) (*models.Booking, error) {
	row := s.DB.QueryRowContext(ctx, `
		SELECT `+bookingSelectColumns+`
		FROM bookings
		WHERE UPPER(kode_booking) = UPPER(?)
		LIMIT 1
	`, strings.TrimSpace(code))

	return scanBookingRow(row)
}

// SearchBookingsByCodeOrPhone mencari pesanan wisatawan memakai kode booking atau nomor telepon.
func (s *Store) SearchBookingsByCodeOrPhone(ctx context.Context, query string) ([]models.Booking, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil, nil
	}
	digits := normalizePhoneDigits(trimmed)

	var rows *sql.Rows
	var err error
	if len(digits) >= 8 {
		// Cocokkan kode booking ATAU nomor telepon (termasuk awalan 08 vs 628)
		suffix := digits
		if strings.HasPrefix(suffix, "62") && len(suffix) > 9 {
			suffix = "0" + suffix[2:]
		}
		rows, err = s.DB.QueryContext(ctx, `
			SELECT `+bookingSelectColumns+`
			FROM bookings
			WHERE UPPER(kode_booking) = UPPER(?)
			   OR REPLACE(REPLACE(REPLACE(REPLACE(nomor_telepon, ' ', ''), '-', ''), '+', ''), '(', '') = ?
			   OR REPLACE(REPLACE(REPLACE(REPLACE(nomor_telepon, ' ', ''), '-', ''), '+', ''), '(', '') = ?
			ORDER BY created_at DESC, id DESC
			LIMIT 20
		`, trimmed, digits, suffix)
	} else {
		rows, err = s.DB.QueryContext(ctx, `
			SELECT `+bookingSelectColumns+`
			FROM bookings
			WHERE UPPER(kode_booking) = UPPER(?)
			ORDER BY created_at DESC, id DESC
			LIMIT 20
		`, trimmed)
	}
	if err != nil {
		return nil, fmt.Errorf("cari booking: %w", err)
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

// ConfirmBookingPayment memperbarui metode bayar, bukti bayar, dan mengubah status ke MENUNGGU_VERIFIKASI (FR-07, FR-08, Figma 13.1).
func (s *Store) ConfirmBookingPayment(ctx context.Context, code, method, proofURL string) (*models.Booking, error) {
	existing, err := s.GetBookingByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if method == "" {
		method = existing.MetodePembayaran
	}
	if proofURL == "" {
		proofURL = existing.BuktiPembayaranURL
	}

	nextStatus := existing.StatusPembayaran
	if existing.StatusPembayaran == models.StatusMenungguBayar || existing.StatusPembayaran == models.StatusPembayaranGagal {
		nextStatus = models.StatusMenungguVerifikasi
	}

	_, err = s.DB.ExecContext(ctx, `
		UPDATE bookings
		SET metode_pembayaran = ?,
		    bukti_pembayaran_url = ?,
		    status_pembayaran = ?,
		    catatan_pembayaran = '',
		    updated_at = CURRENT_TIMESTAMP
		WHERE UPPER(kode_booking) = UPPER(?)
	`, method, proofURL, string(nextStatus), strings.TrimSpace(code))
	if err != nil {
		return nil, fmt.Errorf("konfirmasi pembayaran booking %s: %w", code, err)
	}

	return s.GetBookingByCode(ctx, code)
}

// CreateReview menyimpan ulasan baru wisatawan (FR-10).
func (s *Store) CreateReview(ctx context.Context, rev *models.Review) (*models.Review, error) {
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO reviews (nama_wisatawan, rating, komentar, tanggal_kunjungan, is_published)
		VALUES (?, ?, ?, ?, 1)
	`, rev.NamaWisatawan, rev.Rating, rev.Komentar, rev.TanggalKunjungan)
	if err != nil {
		return nil, fmt.Errorf("simpan ulasan: %w", err)
	}
	id, err := res.LastInsertId()
	if err == nil {
		rev.ID = id
	}
	rev.IsPublished = true
	rev.CreatedAt = time.Now()
	return rev, nil
}

// ReviewStats mengembalikan rata-rata rating dan jumlah ulasan terpublikasi.
func (s *Store) ReviewStats(ctx context.Context) (float64, int, error) {
	var avg sql.NullFloat64
	var total int
	err := s.DB.QueryRowContext(ctx, `
		SELECT AVG(rating), COUNT(1)
		FROM reviews
		WHERE is_published = 1
	`).Scan(&avg, &total)
	if err != nil {
		return 0, 0, err
	}
	if !avg.Valid {
		return 0, total, nil
	}
	return avg.Float64, total, nil
}

type bookingScanner interface {
	Scan(dest ...any) error
}

func scanBookingRow(scanner bookingScanner) (*models.Booking, error) {
	var b models.Booking
	var status string
	var verifiedBy sql.NullInt64
	var createdRaw, updatedRaw string
	if err := scanner.Scan(
		&b.ID, &b.KodeBooking, &b.KodeTransaksi, &b.NamaLengkap, &b.Email, &b.NomorTelepon,
		&b.JenisTiket, &b.TanggalKunjungan, &b.JumlahTiket, &b.TotalHarga,
		&b.MetodePembayaran, &status, &b.BuktiPembayaranURL,
		&b.Catatan, &b.CatatanPembayaran, &verifiedBy, &createdRaw, &updatedRaw,
	); err != nil {
		return nil, err
	}
	if b.KodeTransaksi == "" {
		b.KodeTransaksi = "TRX-" + strings.TrimPrefix(b.KodeBooking, "PR-")
	}
	b.StatusPembayaran = models.BookingStatus(status)
	if verifiedBy.Valid {
		v := verifiedBy.Int64
		b.VerifiedBy = &v
	}
	b.CreatedAt = parseSQLiteTime(createdRaw)
	b.UpdatedAt = parseSQLiteTime(updatedRaw)
	return &b, nil
}

func normalizePhoneDigits(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
