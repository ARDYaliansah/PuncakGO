package database

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"puncakGO/internal/auth"
	"puncakGO/internal/models"
)

// Seed mengisi data awal realistis Wisata Desa Puncak Ratu secara idempoten.
func (s *Store) Seed(ctx context.Context) error {
	if err := s.seedDestinationInfo(ctx); err != nil {
		return err
	}
	if err := s.seedUsers(ctx); err != nil {
		return err
	}
	if err := s.seedFacilities(ctx); err != nil {
		return err
	}
	if err := s.seedBookings(ctx); err != nil {
		return err
	}
	if err := s.seedReviews(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Store) seedDestinationInfo(ctx context.Context) error {
	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(1) FROM destination_info`).Scan(&count); err != nil {
		return fmt.Errorf("cek destination_info: %w", err)
	}
	if count > 0 {
		return nil
	}

	ewallets := []models.EWalletAccount{
		{Provider: "DANA", AccountNumber: "0812-3456-7890", AccountName: "Pokdarwis Puncak Ratu"},
		{Provider: "OVO", AccountNumber: "0812-3456-7890", AccountName: "Pokdarwis Puncak Ratu"},
		{Provider: "GoPay", AccountNumber: "0812-3456-7890", AccountName: "Wisata Desa Puncak Ratu"},
		{Provider: "ShopeePay", AccountNumber: "0812-3456-7890", AccountName: "Wisata Desa Puncak Ratu"},
	}
	ewalletJSON, err := json.Marshal(ewallets)
	if err != nil {
		return fmt.Errorf("marshal ewallet_info: %w", err)
	}

	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO destination_info (
			nama_wisata, tagline, deskripsi, alamat,
			harga_tiket_reguler, harga_tiket_paket, keterangan_paket,
			jam_operasional, latitude, longitude, google_maps_url,
			whatsapp_number, whatsapp_display, qris_merchant_name,
			qris_image_url, ewallet_info, instagram_handle, tiktok_handle
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		"Wisata Desa Puncak Ratu",
		"Temukan sisi lain Madura dari puncak perbukitan hijau Tebul Barat.",
		"Wisata Desa Puncak Ratu adalah destinasi wisata alam perbukitan yang dikelola bersama masyarakat dan Pokdarwis Desa Tebul Barat, Kecamatan Pegantenan, Kabupaten Pamekasan. Pengunjung dapat menikmati hamparan hijau perbukitan Madura, gardu pandang matahari terbit, spot foto estetik, area wisata keluarga, serta ragam kuliner dan produk UMKM lokal.",
		"Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan, Jawa Timur 69361",
		10000,
		35000,
		"Paket Wisata Keluarga: Tiket masuk, akses seluruh spot foto & gardu pandang, voucher minuman tradisional lokal, dan area gazebo bersama.",
		"Setiap hari, 07.00 – 17.30 WIB",
		-7.039722,
		113.489167,
		"https://maps.google.com/?q=Wisata+Puncak+Ratu+Tebul+Barat+Pegantenan+Pamekasan",
		"6281234567890",
		"+62 812-3456-7890",
		"POKDARWIS PUNCAK RATU PAMEKASAN",
		"/static/img/qris-puncakratu.svg",
		string(ewalletJSON),
		"@puncakratu.pamekasan",
		"@puncakratu.official",
	)
	if err != nil {
		return fmt.Errorf("seed destination_info: %w", err)
	}
	return nil
}

func (s *Store) seedUsers(ctx context.Context) error {
	seedAccounts := []struct {
		Nama     string
		Email    string
		Username string
		Password string
		Role     models.Role
		Jabatan  string
	}{
		{
			Nama:     "Admin Pengelola Puncak Ratu",
			Email:    "pengelola@puncakratu.id",
			Username: "pengelola",
			Password: "PuncakRatu#2026",
			Role:     models.RolePengelolaWisata,
			Jabatan:  "Pengelola Utama Wisata Desa",
		},
		{
			Nama:     "Koordinator Pokdarwis Tebul Barat",
			Email:    "pokdarwis@puncakratu.id",
			Username: "pokdarwis",
			Password: "Pokdarwis#2026",
			Role:     models.RolePokdarwis,
			Jabatan:  "Kelompok Sadar Wisata Desa Tebul Barat",
		},
	}

	for _, acc := range seedAccounts {
		var exists int
		if err := s.DB.QueryRowContext(
			ctx,
			`SELECT COUNT(1) FROM users WHERE email = ? OR username = ?`,
			acc.Email, acc.Username,
		).Scan(&exists); err != nil {
			return fmt.Errorf("cek user %s: %w", acc.Username, err)
		}
		if exists > 0 {
			continue
		}

		hash, err := auth.HashPassword(acc.Password)
		if err != nil {
			return fmt.Errorf("hash password %s: %w", acc.Username, err)
		}

		if _, err := s.DB.ExecContext(ctx, `
			INSERT INTO users (nama_lengkap, email, username, password_hash, role, jabatan, is_active)
			VALUES (?, ?, ?, ?, ?, ?, 1)
		`, acc.Nama, acc.Email, acc.Username, hash, string(acc.Role), acc.Jabatan); err != nil {
			return fmt.Errorf("seed user %s: %w", acc.Username, err)
		}
	}

	return nil
}

func (s *Store) seedFacilities(ctx context.Context) error {
	items := []struct {
		Nama       string
		Kategori   models.FacilityCategory
		Deskripsi  string
		HargaMulai int
		JamLayanan string
		Ikon       string
		Urutan     int
	}{
		{
			Nama:       "Panorama Perbukitan Puncak Ratu",
			Kategori:   models.CategoryDayaTarik,
			Deskripsi:  "Hamparan pemandangan perbukitan hijau Pegantenan dari ketinggian dengan udara sejuk dan jalur jalan kaki yang ramah pengunjung.",
			HargaMulai: 0,
			JamLayanan: "07.00 – 17.30 WIB",
			Ikon:       "mountain",
			Urutan:     1,
		},
		{
			Nama:       "Gardu Pandang Puncak Ratu",
			Kategori:   models.CategoryDayaTarik,
			Deskripsi:  "Anjungan pandang kayu bertingkat dengan sudut pandang 360 derajat untuk menikmati pemandangan pagi dan senja khas Pamekasan.",
			HargaMulai: 0,
			JamLayanan: "07.00 – 17.30 WIB",
			Ikon:       "binoculars",
			Urutan:     2,
		},
		{
			Nama:       "Spot Foto Estetik & Ayunan Bukit",
			Kategori:   models.CategoryDayaTarik,
			Deskripsi:  "Rangkaian spot foto bertema alam, jembatan kayu bukit, dan ayunan berlatar lembah hijau untuk mengabadikan momen kunjungan.",
			HargaMulai: 5000,
			JamLayanan: "07.30 – 17.00 WIB",
			Ikon:       "camera",
			Urutan:     3,
		},
		{
			Nama:       "Area Wisata Keluarga & Taman Hijau",
			Kategori:   models.CategoryDayaTarik,
			Deskripsi:  "Ruang terbuka hijau yang aman dan nyaman untuk piknik keluarga, rombongan sekolah, serta kegiatan komunitas.",
			HargaMulai: 0,
			JamLayanan: "07.00 – 17.30 WIB",
			Ikon:       "users",
			Urutan:     4,
		},
		{
			Nama:       "Gazebo & Area Istirahat",
			Kategori:   models.CategoryFasilitas,
			Deskripsi:  "Deretan gazebo teduh dan bangku taman yang tersebar di sekitar bukit untuk bersantai bersama keluarga.",
			HargaMulai: 0,
			JamLayanan: "07.00 – 17.30 WIB",
			Ikon:       "home",
			Urutan:     5,
		},
		{
			Nama:       "Mushola, Toilet Bersih & Parkir Luas",
			Kategori:   models.CategoryFasilitas,
			Deskripsi:  "Fasilitas ibadah nyaman, toilet terawat, pusat informasi Pokdarwis, serta area parkir untuk motor, mobil, dan minibus.",
			HargaMulai: 3000,
			JamLayanan: "07.00 – 17.30 WIB",
			Ikon:       "shield-check",
			Urutan:     6,
		},
		{
			Nama:       "Kuliner Khas Pamekasan & Kedai Kopi Bukit",
			Kategori:   models.CategoryKuliner,
			Deskripsi:  "Sajian kuliner warga Desa Tebul Barat meliputi sate lalat, soto Madura, jagung bakar, es kelapa muda, dan kopi seduh lokal.",
			HargaMulai: 12000,
			JamLayanan: "08.00 – 17.00 WIB",
			Ikon:       "utensils",
			Urutan:     7,
		},
		{
			Nama:       "Galeri Produk UMKM Desa Tebul Barat",
			Kategori:   models.CategoryUMKM,
			Deskripsi:  "Sentra oleh-oleh masyarakat sekitar wisata: keripik singkong rempah, madu lokal Madura, kerajinan anyaman, dan kain batik tulis Pamekasan.",
			HargaMulai: 15000,
			JamLayanan: "08.00 – 17.00 WIB",
			Ikon:       "shopping-bag",
			Urutan:     8,
		},
	}

	for _, item := range items {
		_, err := s.DB.ExecContext(ctx, `
			INSERT OR IGNORE INTO facilities (
				nama, kategori, deskripsi, harga_mulai, jam_layanan, ikon, is_tersedia, urutan
			) VALUES (?, ?, ?, ?, ?, ?, 1, ?)
		`, item.Nama, string(item.Kategori), item.Deskripsi, item.HargaMulai, item.JamLayanan, item.Ikon, item.Urutan)
		if err != nil {
			return fmt.Errorf("seed facility %s: %w", item.Nama, err)
		}
	}
	return nil
}

func (s *Store) seedBookings(ctx context.Context) error {
	bookings := []struct {
		Kode             string
		Nama             string
		Email            string
		Telepon          string
		JenisTiket       string
		Tanggal          string
		Jumlah           int
		Total            int
		Metode           string
		Status           models.BookingStatus
		BuktiURL         string
		Catatan          string
	}{
		{
			Kode:       "PR-20261212-001",
			Nama:       "Siti Aminah",
			Email:      "siti.aminah@contoh.id",
			Telepon:    "081234567101",
			JenisTiket: "PAKET",
			Tanggal:    "2026-12-12",
			Jumlah:     4,
			Total:      140000,
			Metode:     "QRIS",
			Status:     models.StatusTerkonfirmasi,
			BuktiURL:   "/uploads/bukti-pr-001.jpg",
			Catatan:    "Rombongan keluarga dari Pamekasan Kota, datang pukul 08.00 WIB.",
		},
		{
			Kode:       "PR-20261213-002",
			Nama:       "Budi Santoso",
			Email:      "budi.santoso@contoh.id",
			Telepon:    "085234567202",
			JenisTiket: "REGULER",
			Tanggal:    "2026-12-13",
			Jumlah:     3,
			Total:      30000,
			Metode:     "DANA",
			Status:     models.StatusMenungguVerifikasi,
			BuktiURL:   "/uploads/bukti-pr-002.jpg",
			Catatan:    "Sudah transfer via DANA, mohon verifikasi e-ticket.",
		},
		{
			Kode:       "PR-20261214-003",
			Nama:       "Nadia Rahmawati",
			Email:      "nadia.rahma@contoh.id",
			Telepon:    "087834567303",
			JenisTiket: "REGULER",
			Tanggal:    "2026-12-14",
			Jumlah:     2,
			Total:      20000,
			Metode:     "GOPAY",
			Status:     models.StatusMenungguBayar,
			BuktiURL:   "",
			Catatan:    "Kunjungan akhir pekan bersama teman.",
		},
		{
			Kode:       "PR-20261205-004",
			Nama:       "Ahmad Fauzi",
			Email:      "ahmad.fauzi@contoh.id",
			Telepon:    "082134567404",
			JenisTiket: "PAKET",
			Tanggal:    "2026-12-05",
			Jumlah:     5,
			Total:      175000,
			Metode:     "QRIS",
			Status:     models.StatusSelesai,
			BuktiURL:   "/uploads/bukti-pr-004.jpg",
			Catatan:    "Kunjungan keluarga selesai, sangat memuaskan.",
		},
	}

	for _, b := range bookings {
		trxCode := "TRX-" + strings.TrimPrefix(b.Kode, "PR-")
		_, err := s.DB.ExecContext(ctx, `
			INSERT OR IGNORE INTO bookings (
				kode_booking, kode_transaksi, nama_lengkap, email, nomor_telepon,
				jenis_tiket, tanggal_kunjungan, jumlah_tiket, total_harga,
				metode_pembayaran, status_pembayaran, bukti_pembayaran_url, catatan
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			b.Kode, trxCode, b.Nama, b.Email, b.Telepon,
			b.JenisTiket, b.Tanggal, b.Jumlah, b.Total,
			b.Metode, string(b.Status), b.BuktiURL, b.Catatan,
		)
		if err != nil {
			return fmt.Errorf("seed booking %s: %w", b.Kode, err)
		}
	}
	return nil
}

func (s *Store) seedReviews(ctx context.Context) error {
	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(1) FROM reviews`).Scan(&count); err != nil {
		return fmt.Errorf("cek reviews: %w", err)
	}
	if count > 0 {
		return nil
	}

	reviews := []struct {
		Nama     string
		Rating   int
		Komentar string
		Tanggal  string
	}{
		{
			Nama:     "Ahmad Fauzi",
			Rating:   5,
			Komentar: "Pemandangan perbukitan dari gardu pandang sangat sejuk dan rapi. Pemesanan tiket online memudahkan rombongan keluarga kami saat akhir pekan.",
			Tanggal:  "2026-12-05",
		},
		{
			Nama:     "Rina Kartika",
			Rating:   5,
			Komentar: "Spot fotonya terawat dan petugas Pokdarwis sangat ramah. Kopi bukit dan oleh-oleh UMKM warga Tebul Barat wajib dicoba.",
			Tanggal:  "2026-12-01",
		},
		{
			Nama:     "Hendra Wijaya",
			Rating:   4,
			Komentar: "Suasana pagi hari sangat tenang dan cocok untuk wisata keluarga. Akses Google Maps akurat sampai ke area parkir.",
			Tanggal:  "2026-11-28",
		},
		{
			Nama:     "Lailatul Qodriyah",
			Rating:   5,
			Komentar: "Harga tiket sangat terjangkau dengan fasilitas gazebo dan mushola yang bersih. Senang melihat wisata desa di Pamekasan semakin digital.",
			Tanggal:  "2026-11-22",
		},
	}

	for _, r := range reviews {
		if _, err := s.DB.ExecContext(ctx, `
			INSERT INTO reviews (nama_wisatawan, rating, komentar, tanggal_kunjungan, is_published)
			VALUES (?, ?, ?, ?, 1)
		`, r.Nama, r.Rating, r.Komentar, r.Tanggal); err != nil {
			return fmt.Errorf("seed review %s: %w", r.Nama, err)
		}
	}
	return nil
}
