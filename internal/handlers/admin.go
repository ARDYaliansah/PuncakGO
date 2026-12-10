package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"puncakGO/internal/auth"
	"puncakGO/internal/database"
	"puncakGO/internal/models"
)

// AdminLoginPage merender halaman login Pengelola Wisata & Pokdarwis (NFR-04).
func (a *App) AdminLoginPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if auth.UserFromContext(ctx) != nil {
		http.Redirect(w, r, "/admin/pemesanan", http.StatusSeeOther)
		return
	}

	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	var flashSuccess string
	if r.URL.Query().Get("keluar") == "1" {
		flashSuccess = "Anda berhasil keluar dari Dashboard Pengelola."
	}

	a.renderPage(w, "admin_login", PageData{
		Title:        "Masuk Pengelola — PuncakGo",
		ActiveNav:    "admin-login",
		Destination:  dest,
		NextURL:      safeAdminNextURL(r.URL.Query().Get("next")),
		FlashSuccess: flashSuccess,
		Version:      a.Version,
	})
}

// AdminLoginSubmit memproses POST /admin/login dengan verifikasi bcrypt & cookie sesi HttpOnly.
func (a *App) AdminLoginSubmit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, _ := a.Store.GetDestinationInfo(ctx)

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulir masuk tidak valid.", http.StatusBadRequest)
		return
	}

	identifier := strings.TrimSpace(r.FormValue("identifier"))
	password := r.FormValue("password")
	nextURL := safeAdminNextURL(r.FormValue("next"))

	renderLoginErr := func(msg string) {
		w.WriteHeader(http.StatusUnauthorized)
		a.renderPage(w, "admin_login", PageData{
			Title:           "Masuk Pengelola — PuncakGo",
			ActiveNav:       "admin-login",
			Destination:     dest,
			LoginIdentifier: identifier,
			NextURL:         nextURL,
			FlashError:      msg,
			Version:         a.Version,
		})
	}

	if identifier == "" || password == "" {
		renderLoginErr("Kesalahan: Lengkapi email/username dan kata sandi Anda.")
		return
	}

	user, err := a.Store.FindUserByIdentifier(ctx, identifier)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			renderLoginErr("Email/username atau kata sandi tidak sesuai. Periksa kembali kredensial Anda.")
			return
		}
		log.Printf("admin login error: %v", err)
		renderLoginErr("Terjadi kendala sistem saat memeriksa akun. Silakan coba lagi.")
		return
	}

	if !auth.VerifyPassword(user.PasswordHash, password) {
		renderLoginErr("Email/username atau kata sandi tidak sesuai. Periksa kembali kredensial Anda.")
		return
	}

	if err := a.Auth.SetSessionCookie(w, user); err != nil {
		log.Printf("set session cookie: %v", err)
		renderLoginErr("Gagal membuat sesi masuk. Silakan coba lagi.")
		return
	}

	http.Redirect(w, r, nextURL, http.StatusSeeOther)
}

// AdminLogout menghapus sesi pengelola dan mengarahkan ke /admin/login.
func (a *App) AdminLogout(w http.ResponseWriter, r *http.Request) {
	a.Auth.ClearSessionCookie(w)
	http.Redirect(w, r, "/admin/login?keluar=1", http.StatusSeeOther)
}

// AdminRootRedirect mengarahkan /admin ke halaman daftar pemesanan.
func (a *App) AdminRootRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/admin/pemesanan", http.StatusSeeOther)
}

// AdminBookingsPage merender Dashboard Pemesanan Tiket Masuk (FR-11).
func (a *App) AdminBookingsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	filter := database.BookingFilter{
		Query:  strings.TrimSpace(r.URL.Query().Get("q")),
		Status: strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status"))),
		Date:   strings.TrimSpace(r.URL.Query().Get("tanggal")),
	}
	if filter.Status == "" {
		filter.Status = "ALL"
	}

	stats, err := a.Store.GetBookingStats(ctx)
	if err != nil {
		log.Printf("gagal hitung statistik booking: %v", err)
		http.Error(w, "Gagal memuat statistik pemesanan.", http.StatusInternalServerError)
		return
	}

	bookings, err := a.Store.ListBookingsFiltered(ctx, filter)
	if err != nil {
		log.Printf("gagal memuat bookings admin: %v", err)
		http.Error(w, "Gagal memuat daftar pemesanan.", http.StatusInternalServerError)
		return
	}

	var flashSuccess, flashError string
	if msg := r.URL.Query().Get("sukses"); msg != "" {
		flashSuccess = msg
	}
	if msg := r.URL.Query().Get("galat"); msg != "" {
		flashError = msg
	}

	a.renderAdminPage(w, "admin_pemesanan", PageData{
		Title:         "Manajemen Pemesanan — Dashboard Pengelola PuncakGo",
		ActiveNav:     "admin-pemesanan",
		Destination:   dest,
		CurrentUser:   auth.UserFromContext(ctx),
		BookingStats:  stats,
		AdminBookings: bookings,
		BookingFilter: filter,
		FlashSuccess:  flashSuccess,
		FlashError:    flashError,
		Version:       a.Version,
	})
}

// AdminUpdateBookingStatus mengubah status pemesanan (TERKONFIRMASI / SELESAI / DIBATALKAN — FR-11).
func (a *App) AdminUpdateBookingStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user := auth.UserFromContext(ctx)
	code := strings.TrimSpace(r.PathValue("kode"))

	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/pemesanan?galat="+url.QueryEscape("Permintaan perubahan status tidak valid."), http.StatusSeeOther)
		return
	}

	rawStatus := strings.ToUpper(strings.TrimSpace(r.FormValue("status")))
	allowed := map[models.BookingStatus]bool{
		models.StatusTerkonfirmasi: true,
		models.StatusSelesai:       true,
		models.StatusDibatalkan:    true,
	}
	nextStatus := models.BookingStatus(rawStatus)
	if !allowed[nextStatus] {
		http.Redirect(w, r, "/admin/pemesanan?galat="+url.QueryEscape("Status tujuan tidak dikenali."), http.StatusSeeOther)
		return
	}

	updated, err := a.Store.UpdateBookingStatus(ctx, code, nextStatus, user.UserID)
	if err != nil {
		log.Printf("gagal ubah status booking %s: %v", code, err)
		http.Redirect(w, r, "/admin/pemesanan?galat="+url.QueryEscape("Gagal memperbarui status pesanan "+code+"."), http.StatusSeeOther)
		return
	}

	msg := "Status pesanan " + updated.KodeBooking + " berhasil diubah menjadi " + models.StatusLabel(updated.StatusPembayaran) + "."
	http.Redirect(w, r, "/admin/pemesanan?sukses="+url.QueryEscape(msg), http.StatusSeeOther)
}

// AdminContentPage merender halaman Kelola Informasi Wisata, Harga Tiket & Fasilitas/UMKM (FR-12).
func (a *App) AdminContentPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	facilities, err := a.Store.ListAllFacilitiesAdmin(ctx)
	if err != nil {
		http.Error(w, "Gagal memuat daftar fasilitas.", http.StatusInternalServerError)
		return
	}

	a.renderAdminPage(w, "admin_konten", PageData{
		Title:        "Kelola Informasi & Fasilitas — Dashboard Pengelola PuncakGo",
		ActiveNav:    "admin-konten",
		Destination:  dest,
		Facilities:   facilities,
		CurrentUser:  auth.UserFromContext(ctx),
		FlashSuccess: r.URL.Query().Get("sukses"),
		FlashError:   r.URL.Query().Get("galat"),
		Version:      a.Version,
	})
}

// AdminUpdateDestination memproses pembaruan profil wisata, harga tiket, WA, dan QRIS/e-wallet (FR-12).
func (a *App) AdminUpdateDestination(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Formulir tidak valid."), http.StatusSeeOther)
		return
	}

	current, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Data wisata tidak ditemukan."), http.StatusSeeOther)
		return
	}

	hargaReguler, errReg := strconv.Atoi(strings.TrimSpace(r.FormValue("harga_tiket_reguler")))
	hargaPaket, errPak := strconv.Atoi(strings.TrimSpace(r.FormValue("harga_tiket_paket")))
	if errReg != nil || hargaReguler < 0 || errPak != nil || hargaPaket < 0 {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Kesalahan: Harga tiket harus berupa angka positif."), http.StatusSeeOther)
		return
	}

	lat, errLat := strconv.ParseFloat(strings.TrimSpace(r.FormValue("latitude")), 64)
	lng, errLng := strconv.ParseFloat(strings.TrimSpace(r.FormValue("longitude")), 64)
	if errLat != nil {
		lat = current.Latitude
	}
	if errLng != nil {
		lng = current.Longitude
	}

	ewallets := []models.EWalletAccount{
		{
			Provider:      "DANA",
			AccountNumber: strings.TrimSpace(r.FormValue("ewallet_dana_number")),
			AccountName:   strings.TrimSpace(r.FormValue("ewallet_dana_name")),
		},
		{
			Provider:      "OVO",
			AccountNumber: strings.TrimSpace(r.FormValue("ewallet_ovo_number")),
			AccountName:   strings.TrimSpace(r.FormValue("ewallet_ovo_name")),
		},
		{
			Provider:      "GoPay",
			AccountNumber: strings.TrimSpace(r.FormValue("ewallet_gopay_number")),
			AccountName:   strings.TrimSpace(r.FormValue("ewallet_gopay_name")),
		},
		{
			Provider:      "ShopeePay",
			AccountNumber: strings.TrimSpace(r.FormValue("ewallet_shopeepay_number")),
			AccountName:   strings.TrimSpace(r.FormValue("ewallet_shopeepay_name")),
		},
	}

	// Pertahankan e-wallet lama jika seluruh field kosong (misal submit parsial)
	hasAnyEWallet := false
	for _, ew := range ewallets {
		if ew.AccountNumber != "" {
			hasAnyEWallet = true
			break
		}
	}
	if !hasAnyEWallet {
		ewallets = current.EWalletAccounts
	}

	updated := &models.DestinationInfo{
		NamaWisata:        fallbackString(r.FormValue("nama_wisata"), current.NamaWisata),
		Tagline:           fallbackString(r.FormValue("tagline"), current.Tagline),
		Deskripsi:         fallbackString(r.FormValue("deskripsi"), current.Deskripsi),
		Alamat:            fallbackString(r.FormValue("alamat"), current.Alamat),
		HargaTiketReguler: hargaReguler,
		HargaTiketPaket:   hargaPaket,
		KeteranganPaket:   fallbackString(r.FormValue("keterangan_paket"), current.KeteranganPaket),
		JamOperasional:    fallbackString(r.FormValue("jam_operasional"), current.JamOperasional),
		Latitude:          lat,
		Longitude:         lng,
		GoogleMapsURL:     fallbackString(r.FormValue("google_maps_url"), current.GoogleMapsURL),
		WhatsAppNumber:    fallbackString(cleanDigits(r.FormValue("whatsapp_number")), current.WhatsAppNumber),
		WhatsAppDisplay:   fallbackString(r.FormValue("whatsapp_display"), current.WhatsAppDisplay),
		QRISMerchantName:  fallbackString(r.FormValue("qris_merchant_name"), current.QRISMerchantName),
		EWalletAccounts:   ewallets,
		InstagramHandle:   fallbackString(r.FormValue("instagram_handle"), current.InstagramHandle),
		TikTokHandle:      fallbackString(r.FormValue("tiktok_handle"), current.TikTokHandle),
	}

	if err := a.Store.UpdateDestinationInfo(ctx, updated); err != nil {
		log.Printf("update destination error: %v", err)
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Gagal menyimpan informasi wisata."), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/konten?sukses="+url.QueryEscape("Perubahan informasi wisata, harga tiket, dan pembayaran berhasil disimpan dan langsung tayang di halaman wisatawan."), http.StatusSeeOther)
}

// AdminCreateFacility menambahkan fasilitas/daya tarik/kuliner/UMKM baru (FR-12).
func (a *App) AdminCreateFacility(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Formulir fasilitas tidak valid."), http.StatusSeeOther)
		return
	}

	f, errMsg := parseFacilityForm(r)
	if errMsg != "" {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape(errMsg)+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	if _, err := a.Store.CreateFacility(ctx, f); err != nil {
		log.Printf("create facility error: %v", err)
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Gagal menambahkan fasilitas (pastikan nama belum terdaftar).")+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/konten?sukses="+url.QueryEscape("Fasilitas \""+f.Nama+"\" berhasil ditambahkan.")+"#daftar-fasilitas", http.StatusSeeOther)
}

// AdminUpdateFacility memperbarui fasilitas/UMKM (FR-12).
func (a *App) AdminUpdateFacility(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("ID fasilitas tidak valid.")+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Formulir edit fasilitas tidak valid.")+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	f, errMsg := parseFacilityForm(r)
	if errMsg != "" {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape(errMsg)+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}
	f.ID = id

	if err := a.Store.UpdateFacility(ctx, f); err != nil {
		log.Printf("update facility #%d error: %v", id, err)
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Gagal memperbarui fasilitas.")+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/konten?sukses="+url.QueryEscape("Fasilitas \""+f.Nama+"\" berhasil diperbarui.")+"#daftar-fasilitas", http.StatusSeeOther)
}

// AdminDeleteFacility menghapus fasilitas/UMKM (FR-12).
func (a *App) AdminDeleteFacility(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("ID fasilitas tidak valid.")+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	if err := a.Store.DeleteFacility(ctx, id); err != nil {
		log.Printf("delete facility #%d error: %v", id, err)
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Gagal menghapus fasilitas.")+"#daftar-fasilitas", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/konten?sukses="+url.QueryEscape("Fasilitas berhasil dihapus dari katalog.")+"#daftar-fasilitas", http.StatusSeeOther)
}

func parseFacilityForm(r *http.Request) (*models.Facility, string) {
	nama := strings.TrimSpace(r.FormValue("nama"))
	deskripsi := strings.TrimSpace(r.FormValue("deskripsi"))
	kategori := models.FacilityCategory(strings.ToUpper(strings.TrimSpace(r.FormValue("kategori"))))
	jamLayanan := strings.TrimSpace(r.FormValue("jam_layanan"))
	if jamLayanan == "" {
		jamLayanan = "07.00 – 17.30 WIB"
	}

	hargaMulai, errHarga := strconv.Atoi(strings.TrimSpace(r.FormValue("harga_mulai")))
	if errHarga != nil || hargaMulai < 0 {
		hargaMulai = 0
	}
	urutan, errUrutan := strconv.Atoi(strings.TrimSpace(r.FormValue("urutan")))
	if errUrutan != nil || urutan < 0 {
		urutan = 10
	}

	if len([]rune(nama)) < 3 {
		return nil, "Kesalahan: Nama fasilitas minimal 3 karakter."
	}
	if len([]rune(deskripsi)) < 10 {
		return nil, "Kesalahan: Deskripsi fasilitas minimal 10 karakter."
	}

	validCat := kategori == models.CategoryDayaTarik ||
		kategori == models.CategoryFasilitas ||
		kategori == models.CategoryKuliner ||
		kategori == models.CategoryUMKM
	if !validCat {
		return nil, "Kesalahan: Pilih kategori fasilitas yang valid."
	}

	isTersedia := r.FormValue("is_tersedia") != "0"

	return &models.Facility{
		Nama:       nama,
		Kategori:   kategori,
		Deskripsi:  deskripsi,
		HargaMulai: hargaMulai,
		JamLayanan: jamLayanan,
		Ikon:       "sparkles",
		IsTersedia: isTersedia,
		Urutan:     urutan,
	}, ""
}

func safeAdminNextURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "/admin") && !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "/admin/login") {
		return trimmed
	}
	return "/admin/pemesanan"
}

func fallbackString(val, fallback string) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}
