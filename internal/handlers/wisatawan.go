package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"puncakGO/internal/auth"
	"puncakGO/internal/models"
	"puncakGO/internal/qr"
)

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)
	phoneDigits  = regexp.MustCompile(`^\d{10,13}$`)
)

// BookingFormInput menampung nilai formulir pemesanan untuk mempertahankan isian saat validasi gagal.
type BookingFormInput struct {
	NamaLengkap      string
	Email            string
	NomorTelepon     string
	JenisTiket       string
	TanggalKunjungan string
	JumlahTiket      int
	MetodePembayaran string
	Catatan          string
}

// ReviewFormInput menampung nilai formulir ulasan wisatawan.
type ReviewFormInput struct {
	NamaWisatawan    string
	Rating           int
	TanggalKunjungan string
	Komentar         string
}

// BookingPage renders GET /pesan (FR-05).
func (a *App) BookingPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Informasi wisata belum tersedia.", http.StatusInternalServerError)
		return
	}

	selectedType := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("tiket")))
	if selectedType != "PAKET" {
		selectedType = "REGULER"
	}

	today := time.Now().Format("2006-01-02")
	form := BookingFormInput{
		JenisTiket:       selectedType,
		TanggalKunjungan: today,
		JumlahTiket:      1,
		MetodePembayaran: "QRIS",
	}

	a.renderPage(w, "pesan", PageData{
		Title:        "Pesan Tiket — Wisata Desa Puncak Ratu",
		ActiveNav:    "pesan",
		Destination:  dest,
		CurrentUser:  auth.UserFromContext(ctx),
		Version:      a.Version,
		TodayISO:     today,
		BookingForm:  form,
		FormErrors:   map[string]string{},
		WhatsAppText: "Halo Pengelola Wisata Puncak Ratu, saya ingin dibantu terkait pemesanan tiket wisata.",
	})
}

// CreateBookingForm memproses POST /pesan (FR-05, FR-06).
func (a *App) CreateBookingForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Informasi wisata belum tersedia.", http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulir tidak valid.", http.StatusBadRequest)
		return
	}

	qty, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("jumlah_tiket")))
	form := BookingFormInput{
		NamaLengkap:      strings.TrimSpace(r.FormValue("nama_lengkap")),
		Email:            strings.TrimSpace(r.FormValue("email")),
		NomorTelepon:     strings.TrimSpace(r.FormValue("nomor_telepon")),
		JenisTiket:       strings.ToUpper(strings.TrimSpace(r.FormValue("jenis_tiket"))),
		TanggalKunjungan: strings.TrimSpace(r.FormValue("tanggal_kunjungan")),
		JumlahTiket:      qty,
		MetodePembayaran: strings.ToUpper(strings.TrimSpace(r.FormValue("metode_pembayaran"))),
		Catatan:          strings.TrimSpace(r.FormValue("catatan")),
	}
	if form.JenisTiket != "PAKET" {
		form.JenisTiket = "REGULER"
	}
	if !isValidPaymentMethod(form.MetodePembayaran) {
		form.MetodePembayaran = "QRIS"
	}

	fieldErrs := validateBookingInput(form, time.Now())
	if len(fieldErrs) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		a.renderPage(w, "pesan", PageData{
			Title:        "Pesan Tiket — Wisata Desa Puncak Ratu",
			ActiveNav:    "pesan",
			Destination:  dest,
			CurrentUser:  auth.UserFromContext(ctx),
			Version:      a.Version,
			TodayISO:     time.Now().Format("2006-01-02"),
			BookingForm:  form,
			FormErrors:   fieldErrs,
			FlashError:   "Periksa kembali isian formulir pemesanan yang ditandai di bawah ini.",
			WhatsAppText: "Halo Pengelola Wisata Puncak Ratu, saya butuh bantuan saat mengisi formulir pemesanan tiket.",
		})
		return
	}

	unitPrice := dest.HargaTiketReguler
	if form.JenisTiket == "PAKET" {
		unitPrice = dest.HargaTiketPaket
	}

	booking, err := a.Store.CreateBooking(ctx, &models.Booking{
		NamaLengkap:      form.NamaLengkap,
		Email:            form.Email,
		NomorTelepon:     cleanDigits(form.NomorTelepon),
		JenisTiket:       form.JenisTiket,
		TanggalKunjungan: form.TanggalKunjungan,
		JumlahTiket:      form.JumlahTiket,
		TotalHarga:       unitPrice * form.JumlahTiket,
		MetodePembayaran: form.MetodePembayaran,
		StatusPembayaran: models.StatusMenungguBayar,
		Catatan:          form.Catatan,
	})
	if err != nil {
		log.Printf("gagal menyimpan booking: %v", err)
		http.Error(w, "Gagal menyimpan pesanan tiket. Silakan coba lagi.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/pembayaran/"+booking.KodeBooking+"?baru=1", http.StatusSeeOther)
}

// APICreateBooking memproses POST /api/bookings (JSON) untuk integrasi API FR-05 & FR-06.
func (a *App) APICreateBooking(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Informasi wisata belum tersedia."})
		return
	}

	var req struct {
		NamaLengkap      string `json:"nama_lengkap"`
		Email            string `json:"email"`
		NomorTelepon     string `json:"nomor_telepon"`
		JenisTiket       string `json:"jenis_tiket"`
		TanggalKunjungan string `json:"tanggal_kunjungan"`
		JumlahTiket      int    `json:"jumlah_tiket"`
		MetodePembayaran string `json:"metode_pembayaran"`
		Catatan          string `json:"catatan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Format JSON tidak valid."})
		return
	}

	form := BookingFormInput{
		NamaLengkap:      strings.TrimSpace(req.NamaLengkap),
		Email:            strings.TrimSpace(req.Email),
		NomorTelepon:     strings.TrimSpace(req.NomorTelepon),
		JenisTiket:       strings.ToUpper(strings.TrimSpace(req.JenisTiket)),
		TanggalKunjungan: strings.TrimSpace(req.TanggalKunjungan),
		JumlahTiket:      req.JumlahTiket,
		MetodePembayaran: strings.ToUpper(strings.TrimSpace(req.MetodePembayaran)),
		Catatan:          strings.TrimSpace(req.Catatan),
	}
	if form.JenisTiket != "PAKET" {
		form.JenisTiket = "REGULER"
	}
	if !isValidPaymentMethod(form.MetodePembayaran) {
		form.MetodePembayaran = "QRIS"
	}

	fieldErrs := validateBookingInput(form, time.Now())
	if len(fieldErrs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "Validasi pemesanan gagal.",
			"errors":  fieldErrs,
		})
		return
	}

	unitPrice := dest.HargaTiketReguler
	if form.JenisTiket == "PAKET" {
		unitPrice = dest.HargaTiketPaket
	}

	booking, err := a.Store.CreateBooking(ctx, &models.Booking{
		NamaLengkap:      form.NamaLengkap,
		Email:            form.Email,
		NomorTelepon:     cleanDigits(form.NomorTelepon),
		JenisTiket:       form.JenisTiket,
		TanggalKunjungan: form.TanggalKunjungan,
		JumlahTiket:      form.JumlahTiket,
		TotalHarga:       unitPrice * form.JumlahTiket,
		MetodePembayaran: form.MetodePembayaran,
		StatusPembayaran: models.StatusMenungguBayar,
		Catatan:          form.Catatan,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal menyimpan pesanan."})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message":     "Pesanan berhasil dibuat.",
		"booking":     booking,
		"payment_url": "/pembayaran/" + booking.KodeBooking,
	})
}

// PaymentPage menampilkan instruksi pembayaran digital QRIS/e-wallet & E-Ticket (FR-07, FR-08).
func (a *App) PaymentPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	code := strings.TrimSpace(r.PathValue("kode"))
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Informasi wisata belum tersedia.", http.StatusInternalServerError)
		return
	}

	booking, err := a.Store.GetBookingByCode(ctx, code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Redirect(w, r, "/cek-pesanan?q="+code+"&notfound=1", http.StatusSeeOther)
			return
		}
		http.Error(w, "Gagal memuat data pemesanan.", http.StatusInternalServerError)
		return
	}

	var flashSuccess, flashError string
	switch {
	case booking.StatusPembayaran == models.StatusPembayaranGagal:
		if booking.CatatanPembayaran != "" {
			flashError = booking.CatatanPembayaran
		} else {
			flashError = "Pembayaran gagal diverifikasi. Tiket belum diterbitkan — silakan ulangi pembayaran QRIS/e-wallet dan unggah bukti transfer yang valid."
		}
	case r.URL.Query().Get("terkonfirmasi") == "1":
		flashSuccess = "Konfirmasi pembayaran diterima! Status pesanan kini Menunggu Verifikasi pengelola dan E-Ticket Digital Anda sudah tersedia di bawah."
	case r.URL.Query().Get("baru") == "1":
		flashSuccess = "Pesanan tiket berhasil dicatat dengan kode " + booking.KodeBooking + ". Selesaikan pembayaran untuk mengaktifkan E-Ticket Anda."
	}

	waMsg := fmt.Sprintf(
		"Halo Pengelola Wisata Puncak Ratu, saya ingin konfirmasi pesanan dengan Kode Booking %s atas nama %s (Tanggal kunjungan: %s, %d tiket).",
		booking.KodeBooking,
		booking.NamaLengkap,
		booking.TanggalKunjungan,
		booking.JumlahTiket,
	)

	a.renderPage(w, "pembayaran", PageData{
		Title:        "Pembayaran & E-Ticket " + booking.KodeBooking + " — PuncakGo",
		ActiveNav:    "cek-pesanan",
		Destination:  dest,
		Booking:      booking,
		CurrentUser:  auth.UserFromContext(ctx),
		Version:      a.Version,
		FlashSuccess: flashSuccess,
		FlashError:   flashError,
		WhatsAppText: waMsg,
	})
}

// ConfirmPayment memproses konfirmasi pembayaran & unggah bukti bayar (FR-07, FR-08).
func (a *App) ConfirmPayment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	code := strings.TrimSpace(r.PathValue("kode"))

	existing, err := a.Store.GetBookingByCode(ctx, code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Gagal memuat pemesanan.", http.StatusInternalServerError)
		return
	}

	// Batas unggahan 5 MB
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		// Fallback untuk form URL-encoded biasa (misal dari test atau tanpa file)
		if parseErr := r.ParseForm(); parseErr != nil {
			http.Error(w, "Ukuran file maksimal 5 MB atau format formulir tidak valid.", http.StatusBadRequest)
			return
		}
	}

	method := strings.ToUpper(strings.TrimSpace(r.FormValue("metode_pembayaran")))
	if !isValidPaymentMethod(method) {
		method = existing.MetodePembayaran
	}

	proofURL := existing.BuktiPembayaranURL
	if r.MultipartForm != nil {
		file, header, fileErr := r.FormFile("bukti_pembayaran")
		if fileErr == nil {
			defer file.Close()
			savedURL, saveErr := a.savePaymentProof(existing.KodeBooking, header.Filename, file)
			if saveErr != nil {
				dest, _ := a.Store.GetDestinationInfo(ctx)
				w.WriteHeader(http.StatusBadRequest)
				a.renderPage(w, "pembayaran", PageData{
					Title:        "Pembayaran & E-Ticket " + existing.KodeBooking + " — PuncakGo",
					ActiveNav:    "cek-pesanan",
					Destination:  dest,
					Booking:      existing,
					CurrentUser:  auth.UserFromContext(ctx),
					Version:      a.Version,
					FlashError:   saveErr.Error(),
					WhatsAppText: "Halo Pengelola Wisata Puncak Ratu, saya mengalami kendala unggah bukti bayar untuk kode " + existing.KodeBooking + ".",
				})
				return
			}
			proofURL = savedURL
		}
	}

	if _, err := a.Store.ConfirmBookingPayment(ctx, existing.KodeBooking, method, proofURL); err != nil {
		log.Printf("gagal konfirmasi pembayaran %s: %v", existing.KodeBooking, err)
		http.Error(w, "Gagal memperbarui status pembayaran.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/pembayaran/"+existing.KodeBooking+"?terkonfirmasi=1", http.StatusSeeOther)
}

func (a *App) savePaymentProof(bookingCode, originalName string, src io.Reader) (string, error) {
	return a.saveUploadedImage("bukti-"+bookingCode, originalName, src)
}

func (a *App) saveUploadedImage(prefix, originalName string, src io.Reader) (string, error) {
	ext := strings.ToLower(filepath.Ext(originalName))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowed[ext] {
		return "", errors.New("Kesalahan: Format gambar harus JPG, PNG, atau WEBP.")
	}

	if err := os.MkdirAll(a.UploadsDir, 0o755); err != nil {
		return "", fmt.Errorf("gagal menyiapkan folder unggahan: %w", err)
	}

	safePrefix := strings.Map(func(r rune) rune {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, strings.ToLower(prefix))

	fileName := fmt.Sprintf("%s-%d%s", safePrefix, time.Now().UnixNano(), ext)
	targetPath := filepath.Join(a.UploadsDir, fileName)

	dst, err := os.Create(targetPath)
	if err != nil {
		return "", fmt.Errorf("gagal menyimpan file unggahan: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(src, 5<<20)); err != nil {
		return "", fmt.Errorf("gagal menulis file unggahan: %w", err)
	}

	return "/uploads/" + fileName, nil
}

// ServeUpload menyajikan file bukti pembayaran dari direktori unggahan dengan aman.
func (a *App) ServeUpload(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(strings.TrimSpace(r.PathValue("filename")))
	if name == "" || name == "." || name == ".." {
		http.NotFound(w, r)
		return
	}
	fullPath := filepath.Join(a.UploadsDir, name)
	if _, err := os.Stat(fullPath); err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, fullPath)
}

// BookingQRCodeSVG menghasilkan QR Code E-Ticket SVG untuk kode booking tertentu (FR-08).
func (a *App) BookingQRCodeSVG(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.PathValue("kode"))
	booking, err := a.Store.GetBookingByCode(r.Context(), code)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	svg := qr.RenderTicketSVG(booking.KodeBooking)
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(svg))
}

// LookupBookingPage menangani halaman "Cek Pesanan / E-Ticket" (GET /cek-pesanan — FR-08).
func (a *App) LookupBookingPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Informasi wisata belum tersedia.", http.StatusInternalServerError)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	var results []models.Booking
	var flashError string

	if query != "" {
		found, err := a.Store.SearchBookingsByCodeOrPhone(ctx, query)
		if err != nil {
			log.Printf("gagal mencari pesanan: %v", err)
			flashError = "Terjadi kendala saat mencari pesanan. Silakan coba lagi."
		} else {
			results = found
			if len(results) == 0 {
				flashError = fmt.Sprintf("Pesanan dengan kode booking atau nomor telepon %q tidak ditemukan. Periksa kembali penulisan Anda.", query)
			}
		}
	} else if r.URL.Query().Get("notfound") == "1" {
		flashError = "Kode booking yang diminta tidak ditemukan."
	}

	a.renderPage(w, "cek_pesanan", PageData{
		Title:         "Cek Pesanan & E-Ticket — PuncakGo",
		ActiveNav:     "cek-pesanan",
		Destination:   dest,
		SearchQuery:   query,
		SearchResults: results,
		CurrentUser:   auth.UserFromContext(ctx),
		Version:       a.Version,
		FlashError:    flashError,
		WhatsAppText:  "Halo Pengelola Wisata Puncak Ratu, saya ingin menanyakan status pesanan tiket saya.",
	})
}

// CreateReviewForm menangani pengiriman ulasan wisatawan dari beranda (POST /ulasan — FR-10).
func (a *App) CreateReviewForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/?review_err=format#ulasan", http.StatusSeeOther)
		return
	}

	rating, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("rating")))
	input := ReviewFormInput{
		NamaWisatawan:    strings.TrimSpace(r.FormValue("nama_wisatawan")),
		Rating:           rating,
		TanggalKunjungan: strings.TrimSpace(r.FormValue("tanggal_kunjungan")),
		Komentar:         strings.TrimSpace(r.FormValue("komentar")),
	}
	if input.TanggalKunjungan == "" {
		input.TanggalKunjungan = time.Now().Format("2006-01-02")
	}

	if errMsg := validateReviewInput(input); errMsg != "" {
		http.Redirect(w, r, "/?review_err="+errMsg+"#ulasan", http.StatusSeeOther)
		return
	}

	if _, err := a.Store.CreateReview(ctx, &models.Review{
		NamaWisatawan:    input.NamaWisatawan,
		Rating:           input.Rating,
		TanggalKunjungan: input.TanggalKunjungan,
		Komentar:         input.Komentar,
	}); err != nil {
		log.Printf("gagal menyimpan ulasan: %v", err)
		http.Redirect(w, r, "/?review_err=server#ulasan", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/?ulasan=terkirim#ulasan", http.StatusSeeOther)
}

// APICreateReview menangani POST /api/reviews (JSON) untuk FR-10.
func (a *App) APICreateReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NamaWisatawan    string `json:"nama_wisatawan"`
		Rating           int    `json:"rating"`
		TanggalKunjungan string `json:"tanggal_kunjungan"`
		Komentar         string `json:"komentar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Format JSON ulasan tidak valid."})
		return
	}

	input := ReviewFormInput{
		NamaWisatawan:    strings.TrimSpace(req.NamaWisatawan),
		Rating:           req.Rating,
		TanggalKunjungan: strings.TrimSpace(req.TanggalKunjungan),
		Komentar:         strings.TrimSpace(req.Komentar),
	}
	if input.TanggalKunjungan == "" {
		input.TanggalKunjungan = time.Now().Format("2006-01-02")
	}

	if errCode := validateReviewInput(input); errCode != "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"message": reviewErrorText(errCode)})
		return
	}

	created, err := a.Store.CreateReview(r.Context(), &models.Review{
		NamaWisatawan:    input.NamaWisatawan,
		Rating:           input.Rating,
		TanggalKunjungan: input.TanggalKunjungan,
		Komentar:         input.Komentar,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal menyimpan ulasan."})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Terima kasih! Ulasan Anda berhasil dikirim.",
		"review":  created,
	})
}

func validateBookingInput(form BookingFormInput, now time.Time) map[string]string {
	errs := map[string]string{}

	if len([]rune(form.NamaLengkap)) < 3 {
		errs["nama_lengkap"] = "Kesalahan: Masukkan minimal 3 karakter untuk nama lengkap."
	}
	if !emailPattern.MatchString(form.Email) {
		errs["email"] = "Kesalahan: Masukkan alamat email yang valid (contoh: nama@email.id)."
	}
	if !phoneDigits.MatchString(cleanDigits(form.NomorTelepon)) {
		errs["nomor_telepon"] = "Kesalahan: Nomor telepon harus 10–13 digit."
	}

	visitDate, err := time.Parse("2006-01-02", form.TanggalKunjungan)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if err != nil || visitDate.Before(today) {
		errs["tanggal_kunjungan"] = "Kesalahan: Pilih tanggal kunjungan hari ini atau mendatang."
	}

	if form.JumlahTiket < 1 {
		errs["jumlah_tiket"] = "Kesalahan: Jumlah tiket minimal 1."
	} else if form.JumlahTiket > 100 {
		errs["jumlah_tiket"] = "Kesalahan: Untuk rombongan di atas 100 tiket silakan hubungi pengelola via WhatsApp."
	}

	return errs
}

func validateReviewInput(input ReviewFormInput) string {
	if len([]rune(input.NamaWisatawan)) < 3 {
		return "nama"
	}
	if input.Rating < 1 || input.Rating > 5 {
		return "rating"
	}
	if len([]rune(input.Komentar)) < 10 {
		return "komentar"
	}
	if _, err := time.Parse("2006-01-02", input.TanggalKunjungan); err != nil {
		return "tanggal"
	}
	return ""
}

func reviewErrorText(code string) string {
	switch code {
	case "nama":
		return "Kesalahan: Masukkan nama minimal 3 karakter."
	case "rating":
		return "Kesalahan: Pilih rating antara 1 hingga 5 bintang."
	case "komentar":
		return "Kesalahan: Tulis ulasan minimal 10 karakter agar bermanfaat bagi pengunjung lain."
	case "tanggal":
		return "Kesalahan: Pilih tanggal kunjungan yang valid."
	case "server":
		return "Gagal menyimpan ulasan. Silakan coba beberapa saat lagi."
	default:
		return "Periksa kembali isian formulir ulasan Anda."
	}
}

func isValidPaymentMethod(method string) bool {
	switch method {
	case "QRIS", "DANA", "OVO", "GOPAY", "SHOPEEPAY":
		return true
	default:
		return false
	}
}

func cleanDigits(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FacilityFilterGroup mengelompokkan setiap fasilitas/UMKM ke filter eksplorasi FR-03.
func FacilityFilterGroup(f models.Facility) string {
	name := strings.ToLower(f.Nama)
	switch {
	case f.Kategori == models.CategoryKuliner || f.Kategori == models.CategoryUMKM:
		return "Kuliner & UMKM Lokal"
	case strings.Contains(name, "panorama"):
		return "Panorama Perbukitan"
	case strings.Contains(name, "gardu"):
		return "Gardu Pandang"
	case strings.Contains(name, "spot foto"):
		return "Spot Foto"
	case strings.Contains(name, "keluarga"):
		return "Wisata Keluarga"
	default:
		return "Area Istirahat"
	}
}
