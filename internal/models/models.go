package models

import (
	"fmt"
	"strings"
	"time"
)

// Role merepresentasikan peran aktor untuk RBAC (NFR-04).
type Role string

const (
	RoleWisatawan       Role = "WISATAWAN"
	RolePengelolaWisata Role = "PENGELOLA_WISATA"
	RolePokdarwis       Role = "POKDARWIS"
)

// BookingStatus merepresentasikan siklus status pembayaran & reservasi.
type BookingStatus string

const (
	StatusMenungguBayar      BookingStatus = "MENUNGGU_BAYAR"
	StatusMenungguVerifikasi BookingStatus = "MENUNGGU_VERIFIKASI"
	StatusPembayaranGagal    BookingStatus = "PEMBAYARAN_GAGAL"
	StatusTerkonfirmasi      BookingStatus = "TERKONFIRMASI"
	StatusSelesai            BookingStatus = "SELESAI"
	StatusDibatalkan         BookingStatus = "DIBATALKAN"
)

// FacilityCategory merepresentasikan kategori fasilitas, daya tarik, kuliner, dan UMKM lokal.
type FacilityCategory string

const (
	CategoryDayaTarik FacilityCategory = "DAYA_TARIK"
	CategoryFasilitas FacilityCategory = "FASILITAS"
	CategoryKuliner   FacilityCategory = "KULINER"
	CategoryUMKM      FacilityCategory = "UMKM"
)

// EWalletAccount menyimpan informasi kanal pembayaran digital non-QRIS.
type EWalletAccount struct {
	Provider      string `json:"provider"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

// DestinationInfo merepresentasikan tabel destination_info.
type DestinationInfo struct {
	ID                int64            `json:"id"`
	NamaWisata        string           `json:"nama_wisata"`
	Tagline           string           `json:"tagline"`
	Deskripsi         string           `json:"deskripsi"`
	Alamat            string           `json:"alamat"`
	HargaTiketReguler int              `json:"harga_tiket_reguler"`
	HargaTiketPaket   int              `json:"harga_tiket_paket"`
	KeteranganPaket   string           `json:"keterangan_paket"`
	JamOperasional    string           `json:"jam_operasional"`
	Latitude          float64          `json:"latitude"`
	Longitude         float64          `json:"longitude"`
	GoogleMapsURL     string           `json:"google_maps_url"`
	WhatsAppNumber    string           `json:"whatsapp_number"`
	WhatsAppDisplay   string           `json:"whatsapp_display"`
	QRISMerchantName  string           `json:"qris_merchant_name"`
	QRISImageURL      string           `json:"qris_image_url"`
	EWalletInfoRaw    string           `json:"-"`
	EWalletAccounts   []EWalletAccount `json:"ewallet_accounts"`
	InstagramHandle   string           `json:"instagram_handle"`
	TikTokHandle      string           `json:"tiktok_handle"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

// Facility merepresentasikan tabel facilities.
type Facility struct {
	ID         int64            `json:"id"`
	Nama       string           `json:"nama"`
	Kategori   FacilityCategory `json:"kategori"`
	Deskripsi  string           `json:"deskripsi"`
	HargaMulai int              `json:"harga_mulai"`
	JamLayanan string           `json:"jam_layanan"`
	Ikon       string           `json:"ikon"`
	GambarURL  string           `json:"gambar_url"`
	IsTersedia bool             `json:"is_tersedia"`
	Urutan     int              `json:"urutan"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

// Booking merepresentasikan tabel bookings.
type Booking struct {
	ID                 int64         `json:"id"`
	KodeBooking        string        `json:"kode_booking"`
	KodeTransaksi      string        `json:"kode_transaksi"`
	NamaLengkap        string        `json:"nama_lengkap"`
	Email              string        `json:"email"`
	NomorTelepon       string        `json:"nomor_telepon"`
	JenisTiket         string        `json:"jenis_tiket"`
	TanggalKunjungan   string        `json:"tanggal_kunjungan"`
	JumlahTiket        int           `json:"jumlah_tiket"`
	TotalHarga         int           `json:"total_harga"`
	MetodePembayaran   string        `json:"metode_pembayaran"`
	StatusPembayaran   BookingStatus `json:"status_pembayaran"`
	BuktiPembayaranURL string        `json:"bukti_pembayaran_url"`
	Catatan            string        `json:"catatan"`
	CatatanPembayaran  string        `json:"catatan_pembayaran"`
	VerifiedBy         *int64        `json:"verified_by,omitempty"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

// VisitorSummary menyimpan ringkasan data pengunjung untuk dashboard pengelola (Figma 13.2).
type VisitorSummary struct {
	NamaLengkap       string `json:"nama_lengkap"`
	Email             string `json:"email"`
	NomorTelepon      string `json:"nomor_telepon"`
	TotalPesanan      int    `json:"total_pesanan"`
	TotalTiket        int    `json:"total_tiket"`
	TotalBelanja      int    `json:"total_belanja"`
	KunjunganTerakhir string `json:"kunjungan_terakhir"`
	StatusTerakhir    string `json:"status_terakhir"`
}

// Review merepresentasikan tabel reviews.
type Review struct {
	ID               int64     `json:"id"`
	NamaWisatawan    string    `json:"nama_wisatawan"`
	Rating           int       `json:"rating"`
	Komentar         string    `json:"komentar"`
	TanggalKunjungan string    `json:"tanggal_kunjungan"`
	IsPublished      bool      `json:"is_published"`
	CreatedAt        time.Time `json:"created_at"`
}

// User merepresentasikan tabel users (Pengelola Wisata & Pokdarwis).
type User struct {
	ID           int64     `json:"id"`
	NamaLengkap  string    `json:"nama_lengkap"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	Jabatan      string    `json:"jabatan"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// FormatRupiah memformat angka integer menjadi format Rupiah Indonesia (contoh: Rp 10.000).
func FormatRupiah(amount int) string {
	if amount == 0 {
		return "Gratis"
	}
	negative := amount < 0
	if negative {
		amount = -amount
	}
	raw := fmt.Sprintf("%d", amount)
	var parts []string
	for len(raw) > 3 {
		parts = append([]string{raw[len(raw)-3:]}, parts...)
		raw = raw[:len(raw)-3]
	}
	parts = append([]string{raw}, parts...)
	formatted := "Rp " + strings.Join(parts, ".")
	if negative {
		return "-" + formatted
	}
	return formatted
}

// CategoryLabel mengembalikan label kategori fasilitas dalam Bahasa Indonesia yang ringkas.
func CategoryLabel(cat FacilityCategory) string {
	switch cat {
	case CategoryDayaTarik:
		return "Daya Tarik Alam"
	case CategoryFasilitas:
		return "Fasilitas Umum"
	case CategoryKuliner:
		return "Kuliner Lokal"
	case CategoryUMKM:
		return "Produk UMKM"
	default:
		return string(cat)
	}
}

// StatusLabel mengembalikan label status pemesanan dalam Bahasa Indonesia.
func StatusLabel(status BookingStatus) string {
	switch status {
	case StatusMenungguBayar:
		return "Menunggu Pembayaran"
	case StatusMenungguVerifikasi:
		return "Menunggu Verifikasi"
	case StatusPembayaranGagal:
		return "Pembayaran Gagal"
	case StatusTerkonfirmasi:
		return "Terkonfirmasi"
	case StatusSelesai:
		return "Selesai"
	case StatusDibatalkan:
		return "Dibatalkan"
	default:
		return string(status)
	}
}

// PaymentStatusLabel memisahkan status pembayaran dari status pemesanan & tiket (Figma 08).
func PaymentStatusLabel(status BookingStatus) string {
	switch status {
	case StatusMenungguBayar:
		return "Menunggu Pembayaran"
	case StatusMenungguVerifikasi:
		return "Menunggu Verifikasi"
	case StatusPembayaranGagal:
		return "Pembayaran Gagal"
	case StatusTerkonfirmasi, StatusSelesai:
		return "Pembayaran Berhasil"
	case StatusDibatalkan:
		return "Pemesanan Dibatalkan"
	default:
		return string(status)
	}
}

// TicketStatusLabel memisahkan status siklus tiket dari status pembayaran (Figma 08).
func TicketStatusLabel(status BookingStatus) string {
	switch status {
	case StatusTerkonfirmasi:
		return "Tiket Aktif"
	case StatusSelesai:
		return "Selesai Berkunjung"
	case StatusMenungguVerifikasi:
		return "Menunggu Aktivasi"
	case StatusPembayaranGagal:
		return "Tiket Belum Terbit"
	case StatusDibatalkan:
		return "Pemesanan Dibatalkan"
	default:
		return "Belum Dibayar"
	}
}
