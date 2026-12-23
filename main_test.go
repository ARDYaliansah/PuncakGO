package main

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"puncakGO/internal/auth"
	"puncakGO/internal/config"
	"puncakGO/internal/database"
	"puncakGO/internal/handlers"
	"puncakGO/internal/models"
)

func setupTestApp(t *testing.T) (*handlers.App, *database.Store) {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_puncakgo.db")
	store, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("gagal membuka database uji: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	ctx := context.Background()
	if err := store.Migrate(ctx, "db/migrations"); err != nil {
		t.Fatalf("gagal migrasi: %v", err)
	}
	if err := store.Seed(ctx); err != nil {
		t.Fatalf("gagal seed pertama: %v", err)
	}
	// Pastikan seeding idempoten (tidak menggandakan data saat dijalankan ulang)
	if err := store.Seed(ctx); err != nil {
		t.Fatalf("gagal seed kedua (idempoten): %v", err)
	}

	authMgr := auth.NewManager("test-secret-key")
	app, err := handlers.New(store, authMgr, "web/templates", "web/static", version)
	if err != nil {
		t.Fatalf("gagal inisialisasi handlers: %v", err)
	}
	app.UploadsDir = filepath.Join(tmpDir, "uploads")
	return app, store
}

func TestMigrationAndIdempotentSeed(t *testing.T) {
	_, store := setupTestApp(t)

	counts, err := store.TableCounts(context.Background())
	if err != nil {
		t.Fatalf("gagal menghitung baris tabel: %v", err)
	}

	expected := map[string]int{
		"destination_info": 1,
		"facilities":       8,
		"bookings":         4,
		"reviews":          4,
		"users":            2,
	}
	for tbl, want := range expected {
		if got := counts[tbl]; got != want {
			t.Errorf("tabel %s = %d baris, harap %d baris", tbl, got, want)
		}
	}

	// Verifikasi password terenkripsi bcrypt bukan plaintext
	u, err := store.FindUserByIdentifier(context.Background(), "pengelola@puncakratu.id")
	if err != nil {
		t.Fatalf("user pengelola tidak ditemukan: %v", err)
	}
	if u.Role != models.RolePengelolaWisata {
		t.Fatalf("role pengelola = %q, harap %q", u.Role, models.RolePengelolaWisata)
	}
	if !strings.HasPrefix(u.PasswordHash, "$2a$") && !strings.HasPrefix(u.PasswordHash, "$2b$") {
		t.Fatalf("password_hash tidak menggunakan format bcrypt: %q", u.PasswordHash)
	}
	if !auth.VerifyPassword(u.PasswordHash, "PuncakRatu#2026") {
		t.Fatalf("verifikasi password bcrypt gagal untuk akun pengelola")
	}
}

func TestHomeAndPerformanceNFR03(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	elapsed := time.Since(start)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, harap %d", rec.Code, http.StatusOK)
	}
	if elapsed >= 3*time.Second {
		t.Fatalf("NFR-03 gagal: waktu render beranda %v melebihi batas 3 detik", elapsed)
	}

	body := rec.Body.String()
	mustContain := []string{
		"Jelajahi Puncak Ratu",
		"Wisata Desa Puncak Ratu",
		"tokens.css",
		"fonts.googleapis.com/css2?family=Inter",
		"Rp 10.000",
		"Rp 35.000",
		"data-pg-facility-search",
		"Panorama Perbukitan",
		"Gardu Pandang",
		"Spot Foto",
		"Wisata Keluarga",
		"Area Istirahat",
		"Kuliner &amp; UMKM Lokal",
		"openstreetmap.org/export/embed.html",
		"Buka Google Maps",
		"pg-wa-fab",
		`action="/ulasan"`,
		`/cek-pesanan`,
	}
	for _, needle := range mustContain {
		if !strings.Contains(body, needle) {
			t.Errorf("halaman beranda tidak memuat konten wajib %q", needle)
		}
	}
}

func TestWisatawanBookingPaymentAndETicketFlow(t *testing.T) {
	app, store := setupTestApp(t)
	router := app.Routes()

	// 1. Halaman formulir pemesanan
	getFormReq := httptest.NewRequest(http.MethodGet, "/pesan?tiket=PAKET", nil)
	getFormRec := httptest.NewRecorder()
	router.ServeHTTP(getFormRec, getFormReq)
	if getFormRec.Code != http.StatusOK {
		t.Fatalf("GET /pesan status = %d, harap %d", getFormRec.Code, http.StatusOK)
	}

	// 2. Tanggal masa lalu harus ditolak (422)
	pastForm := url.Values{
		"nama_lengkap":      {"Dewi Lestari"},
		"email":             {"dewi@contoh.id"},
		"nomor_telepon":     {"081345678901"},
		"jenis_tiket":       {"PAKET"},
		"tanggal_kunjungan": {"2020-01-01"},
		"jumlah_tiket":      {"2"},
		"metode_pembayaran": {"QRIS"},
	}
	badReq := httptest.NewRequest(http.MethodPost, "/pesan", strings.NewReader(pastForm.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("POST /pesan tanggal masa lalu = %d, harap %d", badRec.Code, http.StatusUnprocessableEntity)
	}

	// 3. Pemesanan valid (3 tiket PAKET = Rp 105.000) -> status awal MENUNGGU_BAYAR
	futureDate := time.Now().AddDate(0, 0, 3).Format("2006-01-02")
	validForm := url.Values{
		"nama_lengkap":      {"Dewi Lestari"},
		"email":             {"dewi@contoh.id"},
		"nomor_telepon":     {"081345678901"},
		"jenis_tiket":       {"PAKET"},
		"tanggal_kunjungan": {futureDate},
		"jumlah_tiket":      {"3"},
		"metode_pembayaran": {"DANA"},
		"catatan":           {"Datang pagi hari"},
	}
	createReq := httptest.NewRequest(http.MethodPost, "/pesan", strings.NewReader(validForm.Encode()))
	createReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /pesan valid = %d, harap %d", createRec.Code, http.StatusSeeOther)
	}

	loc := createRec.Header().Get("Location")
	if !strings.HasPrefix(loc, "/pembayaran/PR-") {
		t.Fatalf("redirect lokasi tidak valid: %q", loc)
	}
	code := strings.TrimPrefix(strings.Split(loc, "?")[0], "/pembayaran/")

	saved, err := store.GetBookingByCode(context.Background(), code)
	if err != nil {
		t.Fatalf("booking %s tidak ditemukan di database: %v", code, err)
	}
	if saved.TotalHarga != 105000 {
		t.Fatalf("total_harga = %d, harap 105000", saved.TotalHarga)
	}
	if saved.StatusPembayaran != models.StatusMenungguBayar {
		t.Fatalf("status awal = %s, harap %s", saved.StatusPembayaran, models.StatusMenungguBayar)
	}

	// 4. Halaman instruksi pembayaran (QRIS + E-Wallet + tombol salin)
	payGetReq := httptest.NewRequest(http.MethodGet, "/pembayaran/"+code, nil)
	payGetRec := httptest.NewRecorder()
	router.ServeHTTP(payGetRec, payGetReq)
	if payGetRec.Code != http.StatusOK {
		t.Fatalf("GET /pembayaran/%s = %d, harap %d", code, payGetRec.Code, http.StatusOK)
	}
	for _, want := range []string{"POKDARWIS PUNCAK RATU PAMEKASAN", "DANA", "OVO", "GoPay", "ShopeePay", "Salin Nominal"} {
		if !strings.Contains(payGetRec.Body.String(), want) {
			t.Errorf("halaman pembayaran tidak memuat %q", want)
		}
	}

	// 5. Konfirmasi pembayaran + unggah bukti bayar -> ubah ke MENUNGGU_VERIFIKASI & tampilkan E-Ticket
	var multipartBuf bytes.Buffer
	mw := multipart.NewWriter(&multipartBuf)
	_ = mw.WriteField("metode_pembayaran", "DANA")
	fw, err := mw.CreateFormFile("bukti_pembayaran", "bukti-transfer.png")
	if err != nil {
		t.Fatalf("buat form file: %v", err)
	}
	_, _ = fw.Write([]byte("\x89PNG\r\n\x1a\nfake-png-content"))
	_ = mw.Close()

	confirmReq := httptest.NewRequest(http.MethodPost, "/pembayaran/"+code+"/konfirmasi", &multipartBuf)
	confirmReq.Header.Set("Content-Type", mw.FormDataContentType())
	confirmRec := httptest.NewRecorder()
	router.ServeHTTP(confirmRec, confirmReq)
	if confirmRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /pembayaran/%s/konfirmasi = %d, harap %d", code, confirmRec.Code, http.StatusSeeOther)
	}

	updated, err := store.GetBookingByCode(context.Background(), code)
	if err != nil {
		t.Fatalf("ambil booking setelah konfirmasi: %v", err)
	}
	if updated.StatusPembayaran != models.StatusMenungguVerifikasi {
		t.Fatalf("status setelah konfirmasi = %s, harap %s", updated.StatusPembayaran, models.StatusMenungguVerifikasi)
	}
	if !strings.HasPrefix(updated.BuktiPembayaranURL, "/uploads/bukti-") {
		t.Fatalf("bukti_pembayaran_url tidak tersimpan: %q", updated.BuktiPembayaranURL)
	}

	// 6. E-Ticket muncul di halaman pembayaran & endpoint QR SVG valid
	eticketReq := httptest.NewRequest(http.MethodGet, "/pembayaran/"+code+"?terkonfirmasi=1", nil)
	eticketRec := httptest.NewRecorder()
	router.ServeHTTP(eticketRec, eticketReq)
	if !strings.Contains(eticketRec.Body.String(), `id="eticket-card"`) || !strings.Contains(eticketRec.Body.String(), "Cetak / Simpan E-Ticket") {
		t.Fatalf("E-Ticket Digital tidak tampil setelah konfirmasi pembayaran")
	}

	qrReq := httptest.NewRequest(http.MethodGet, "/api/bookings/"+code+"/qr.svg", nil)
	qrRec := httptest.NewRecorder()
	router.ServeHTTP(qrRec, qrReq)
	if qrRec.Code != http.StatusOK || !strings.Contains(qrRec.Body.String(), "<svg") {
		t.Fatalf("GET QR SVG gagal: status=%d", qrRec.Code)
	}

	// 7. Cek Pesanan via kode booking dan via nomor telepon
	for _, query := range []string{code, "081345678901"} {
		lookupReq := httptest.NewRequest(http.MethodGet, "/cek-pesanan?q="+url.QueryEscape(query), nil)
		lookupRec := httptest.NewRecorder()
		router.ServeHTTP(lookupRec, lookupReq)
		if lookupRec.Code != http.StatusOK || !strings.Contains(lookupRec.Body.String(), code) {
			t.Errorf("GET /cek-pesanan?q=%s gagal menemukan kode booking %s", query, code)
		}
	}
}

func TestCustomerReviewSubmissionFR10(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	form := url.Values{
		"nama_wisatawan":    {"Fajar Pratama"},
		"rating":            {"5"},
		"tanggal_kunjungan": {time.Now().Format("2006-01-02")},
		"komentar":          {"Pemandangan bukit pagi hari luar biasa dan pelayanan Pokdarwis ramah sekali."},
	}
	req := httptest.NewRequest(http.MethodPost, "/ulasan", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /ulasan = %d, harap %d", rec.Code, http.StatusSeeOther)
	}

	homeReq := httptest.NewRequest(http.MethodGet, "/?ulasan=terkirim", nil)
	homeRec := httptest.NewRecorder()
	router.ServeHTTP(homeRec, homeReq)
	body := homeRec.Body.String()
	if !strings.Contains(body, "Fajar Pratama") || !strings.Contains(body, "Terima kasih! Ulasan pengalaman wisata Anda berhasil dikirim.") {
		t.Fatalf("ulasan baru atau notifikasi sukses tidak tampil di halaman beranda")
	}
}

func TestRBACAdminBookingsProtectionNFR04(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	// 1. Wisatawan (tanpa autentikasi) harus ditolak mengakses data pemesanan (NFR-04)
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/admin/bookings", nil)
	unauthRec := httptest.NewRecorder()
	router.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/admin/bookings tanpa sesi = %d, harap %d", unauthRec.Code, http.StatusUnauthorized)
	}

	// 2. Masuk sebagai Pokdarwis
	payload, _ := json.Marshal(map[string]string{
		"identifier": "pokdarwis",
		"password":   "Pokdarwis#2026",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(payload))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("POST /api/auth/login status = %d, harap %d; body=%s", loginRec.Code, http.StatusOK, loginRec.Body.String())
	}

	cookies := loginRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("cookie sesi tidak diterbitkan setelah login")
	}

	// 3. Akses /api/admin/bookings dengan sesi Pokdarwis harus berhasil
	authReq := httptest.NewRequest(http.MethodGet, "/api/admin/bookings", nil)
	for _, c := range cookies {
		authReq.AddCookie(c)
	}
	authRec := httptest.NewRecorder()
	router.ServeHTTP(authRec, authReq)
	if authRec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/bookings dengan sesi = %d, harap %d", authRec.Code, http.StatusOK)
	}

	var resp struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(authRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("gagal decode respons bookings: %v", err)
	}
	if resp.Total != 4 {
		t.Fatalf("total bookings = %d, harap 4", resp.Total)
	}
}

func TestHealthAndPublicAPIs(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	endpoints := []string{"/health", "/api/destination", "/api/facilities", "/api/reviews", "/api/auth/me"}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s status = %d, harap %d", ep, rec.Code, http.StatusOK)
		}
	}
}

func TestUIKitPageAndComponentSpecs(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	req := httptest.NewRequest(http.MethodGet, "/ui-kit", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /ui-kit status = %d, harap %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	mustContain := []string{
		"components.css",
		"/static/js/ui.js",
		"pg-elevation-light",
		"pg-elevation-medium",
		"pg-elevation-high",
		"pg-btn--primary",
		"pg-btn--outline",
		"pg-btn--ghost",
		"pg-btn--danger",
		"pg-btn--success",
		"pg-btn--loading",
		"Memproses pembayaran...",
		`data-pg-input="nama_pengguna"`,
		`data-pg-input="email"`,
		`data-pg-input="nomor_telepon"`,
		`data-pg-input="tanggal_kunjungan"`,
		`data-pg-input="jumlah_tiket"`,
		`data-pg-input="pencarian_wisata"`,
		`data-pg-input="kata_sandi"`,
		"data-pg-toggle-password",
		"pg-badge--primary",
		"pg-modal-dialog",
	}
	for _, needle := range mustContain {
		if !strings.Contains(body, needle) {
			t.Errorf("halaman /ui-kit tidak memuat spesifikasi komponen wajib %q", needle)
		}
	}
}

func loginAdminHelper(t *testing.T, router http.Handler, identifier, password string) []*http.Cookie {
	t.Helper()
	form := url.Values{
		"identifier": {identifier},
		"password":   {password},
	}
	req := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/login = %d, harap %d", rec.Code, http.StatusSeeOther)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("login admin tidak menerbitkan cookie sesi")
	}
	return cookies
}

func TestAdminAuthAndRBACRedirectNFR04(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	// 1. Akses publik ke /admin/* tanpa sesi wajib diarahkan ke /admin/login (NFR-04)
	for _, protectedPath := range []string{"/admin", "/admin/pemesanan", "/admin/konten"} {
		req := httptest.NewRequest(http.MethodGet, protectedPath, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/admin/login") {
			t.Errorf("GET %s tanpa sesi = %d (loc=%q), harap redirect ke /admin/login", protectedPath, rec.Code, rec.Header().Get("Location"))
		}
	}

	// 2. Halaman login tampil dengan input standar & toggle sandi
	loginPageReq := httptest.NewRequest(http.MethodGet, "/admin/login", nil)
	loginPageRec := httptest.NewRecorder()
	router.ServeHTTP(loginPageRec, loginPageReq)
	if loginPageRec.Code != http.StatusOK || !strings.Contains(loginPageRec.Body.String(), "data-pg-toggle-password") {
		t.Fatalf("GET /admin/login gagal merender formulir login standar")
	}

	// 3. Kata sandi salah ditolak (401)
	badForm := url.Values{"identifier": {"pengelola"}, "password": {"SalahBanget123"}}
	badReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(badForm.Encode()))
	badReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /admin/login password salah = %d, harap %d", badRec.Code, http.StatusUnauthorized)
	}

	// 4. Login sukses + logout membersihkan sesi
	cookies := loginAdminHelper(t, router, "pengelola@puncakratu.id", "PuncakRatu#2026")
	logoutReq := httptest.NewRequest(http.MethodPost, "/admin/logout", nil)
	for _, c := range cookies {
		logoutReq.AddCookie(c)
	}
	logoutRec := httptest.NewRecorder()
	router.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusSeeOther || !strings.Contains(logoutRec.Header().Get("Location"), "/admin/login?keluar=1") {
		t.Fatalf("POST /admin/logout gagal redirect keluar")
	}
}

func TestAdminBookingManagementFR11(t *testing.T) {
	app, store := setupTestApp(t)
	router := app.Routes()
	cookies := loginAdminHelper(t, router, "pokdarwis", "Pokdarwis#2026")

	// 1. Tampilkan daftar pemesanan + statistik + filter
	listReq := httptest.NewRequest(http.MethodGet, "/admin/pemesanan?status=MENUNGGU_VERIFIKASI&q=Budi", nil)
	for _, c := range cookies {
		listReq.AddCookie(c)
	}
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /admin/pemesanan = %d, harap %d", listRec.Code, http.StatusOK)
	}
	body := listRec.Body.String()
	for _, want := range []string{"Total Pesanan", "Menunggu Verifikasi", "Terkonfirmasi", "Total Pengunjung", "PR-20261213-002", "modal-booking-detail", "modal-confirm-cancel-booking"} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard /admin/pemesanan tidak memuat %q", want)
		}
	}

	// 2. Ubah status PR-20261213-002 -> TERKONFIRMASI -> SELESAI
	for _, nextStatus := range []models.BookingStatus{models.StatusTerkonfirmasi, models.StatusSelesai} {
		form := url.Values{"status": {string(nextStatus)}}
		req := httptest.NewRequest(http.MethodPost, "/admin/pemesanan/PR-20261213-002/status", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("POST status %s = %d, harap %d", nextStatus, rec.Code, http.StatusSeeOther)
		}
		updated, err := store.GetBookingByCode(context.Background(), "PR-20261213-002")
		if err != nil || updated.StatusPembayaran != nextStatus || updated.VerifiedBy == nil {
			t.Fatalf("status booking setelah update = %v (verifiedBy=%v), harap %s", updated, updated.VerifiedBy, nextStatus)
		}
	}

	// 3. Batalkan pesanan PR-20261214-003 -> DIBATALKAN
	cancelForm := url.Values{"status": {string(models.StatusDibatalkan)}}
	cancelReq := httptest.NewRequest(http.MethodPost, "/admin/pemesanan/PR-20261214-003/status", strings.NewReader(cancelForm.Encode()))
	cancelReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		cancelReq.AddCookie(c)
	}
	cancelRec := httptest.NewRecorder()
	router.ServeHTTP(cancelRec, cancelReq)
	canceled, _ := store.GetBookingByCode(context.Background(), "PR-20261214-003")
	if canceled.StatusPembayaran != models.StatusDibatalkan {
		t.Fatalf("status booking setelah pembatalan = %s, harap DIBATALKAN", canceled.StatusPembayaran)
	}
}

func TestAdminContentAndFacilityCRUDFR12(t *testing.T) {
	app, store := setupTestApp(t)
	router := app.Routes()
	cookies := loginAdminHelper(t, router, "pengelola", "PuncakRatu#2026")

	// 1. Buka halaman /admin/konten
	getReq := httptest.NewRequest(http.MethodGet, "/admin/konten", nil)
	for _, c := range cookies {
		getReq.AddCookie(c)
	}
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /admin/konten = %d, harap %d", getRec.Code, http.StatusOK)
	}

	// 2. Perbarui harga tiket & profil destinasi -> langsung tampil di beranda publik
	destForm := url.Values{
		"nama_wisata":         {"Wisata Desa Puncak Ratu"},
		"tagline":             {"Pesona perbukitan hijau Tebul Barat Pamekasan."},
		"deskripsi":           {"Destinasi wisata alam desa yang dikelola Pokdarwis Tebul Barat dengan fasilitas lengkap."},
		"alamat":              {"Desa Tebul Barat, Kec. Pegantenan, Kab. Pamekasan, Jawa Timur 69361"},
		"harga_tiket_reguler": {"12000"},
		"harga_tiket_paket":   {"40000"},
		"keterangan_paket":    {"Paket wisata lengkap + spot foto + minuman lokal."},
		"jam_operasional":     {"Setiap hari, 07.00 – 18.00 WIB"},
		"google_maps_url":     {"https://maps.google.com/?q=Wisata+Puncak+Ratu+Tebul+Barat+Pegantenan+Pamekasan"},
		"whatsapp_number":     {"6281299998888"},
		"whatsapp_display":    {"+62 812-9999-8888"},
		"qris_merchant_name":  {"POKDARWIS PUNCAK RATU RESMI"},
	}
	destReq := httptest.NewRequest(http.MethodPost, "/admin/konten/destinasi", strings.NewReader(destForm.Encode()))
	destReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		destReq.AddCookie(c)
	}
	destRec := httptest.NewRecorder()
	router.ServeHTTP(destRec, destReq)
	if destRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/konten/destinasi = %d, harap %d", destRec.Code, http.StatusSeeOther)
	}

	// Cek halaman publik mencerminkan harga & jam buka baru
	pubReq := httptest.NewRequest(http.MethodGet, "/", nil)
	pubRec := httptest.NewRecorder()
	router.ServeHTTP(pubRec, pubReq)
	for _, want := range []string{"Rp 12.000", "Rp 40.000", "07.00 – 18.00 WIB"} {
		if !strings.Contains(pubRec.Body.String(), want) {
			t.Errorf("beranda publik belum mencerminkan pembaruan admin %q", want)
		}
	}

	// 3. Tambah fasilitas UMKM baru -> muncul di publik
	createFac := url.Values{
		"nama":        {"Kedai Madu Hutan Tebul Barat"},
		"kategori":    {"UMKM"},
		"harga_mulai": {"25000"},
		"jam_layanan": {"08.00 – 17.00 WIB"},
		"urutan":      {"12"},
		"deskripsi":   {"Madu hutan murni hasil panen warga sekitar perbukitan Puncak Ratu."},
	}
	createFacReq := httptest.NewRequest(http.MethodPost, "/admin/konten/fasilitas", strings.NewReader(createFac.Encode()))
	createFacReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		createFacReq.AddCookie(c)
	}
	createFacRec := httptest.NewRecorder()
	router.ServeHTTP(createFacRec, createFacReq)
	if createFacRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /admin/konten/fasilitas = %d, harap %d", createFacRec.Code, http.StatusSeeOther)
	}

	// Cari ID fasilitas baru
	allFacs, _ := store.ListAllFacilitiesAdmin(context.Background())
	var newID int64
	for _, f := range allFacs {
		if f.Nama == "Kedai Madu Hutan Tebul Barat" {
			newID = f.ID
			break
		}
	}
	if newID == 0 {
		t.Fatalf("fasilitas baru tidak tersimpan di database")
	}

	// 4. Edit fasilitas -> perubahan muncul di publik
	editFac := url.Values{
		"nama":        {"Sentra Madu Asli Puncak Ratu"},
		"kategori":    {"UMKM"},
		"harga_mulai": {"30000"},
		"jam_layanan": {"08.00 – 17.00 WIB"},
		"urutan":      {"12"},
		"is_tersedia": {"1"},
		"deskripsi":   {"Madu asli Pamekasan kemasan botol oleh-oleh UMKM Desa Tebul Barat."},
	}
	editReq := httptest.NewRequest(http.MethodPost, "/admin/konten/fasilitas/"+itoa64(newID)+"/edit", strings.NewReader(editFac.Encode()))
	editReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		editReq.AddCookie(c)
	}
	editRec := httptest.NewRecorder()
	router.ServeHTTP(editRec, editReq)
	if editRec.Code != http.StatusSeeOther {
		t.Fatalf("POST edit fasilitas = %d, harap %d", editRec.Code, http.StatusSeeOther)
	}

	pubAfterEdit := httptest.NewRecorder()
	router.ServeHTTP(pubAfterEdit, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(pubAfterEdit.Body.String(), "Sentra Madu Asli Puncak Ratu") {
		t.Fatalf("perubahan nama fasilitas tidak tampil di halaman publik")
	}

	// 5. Hapus fasilitas -> hilang dari publik
	delReq := httptest.NewRequest(http.MethodPost, "/admin/konten/fasilitas/"+itoa64(newID)+"/hapus", nil)
	for _, c := range cookies {
		delReq.AddCookie(c)
	}
	delRec := httptest.NewRecorder()
	router.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusSeeOther {
		t.Fatalf("POST hapus fasilitas = %d, harap %d", delRec.Code, http.StatusSeeOther)
	}

	pubAfterDel := httptest.NewRecorder()
	router.ServeHTTP(pubAfterDel, httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Contains(pubAfterDel.Body.String(), "Sentra Madu Asli Puncak Ratu") {
		t.Fatalf("fasilitas yang sudah dihapus masih tampil di halaman publik")
	}
}

func itoa64(v int64) string {
	return string(bytes.TrimSpace([]byte(strings.TrimSpace(jsonNumber(v)))))
}

func jsonNumber(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestFigma08To13UIKitAndComponents(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()

	req := httptest.NewRequest(http.MethodGet, "/ui-kit", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /ui-kit = %d, harap %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	expected := []string{
		"Katalog Lencana Status",
		"Tidak Tersedia",
		"Menunggu Pembayaran",
		"Pembayaran Berhasil",
		"Pemesanan Berhasil",
		"Pemesanan Dibatalkan",
		"Tiket Aktif",
		"6 Resep Kartu Standar PuncakGo",
		"card.wisata",
		"card.fasilitas",
		"card.harga",
		"card.pemesanan",
		"card.statistik",
		"card.ulasan",
		"pg-breadcrumb",
		"Tidak ada data yang cocok",
		"Hapus filter",
		"Memuat data pemesanan...",
		"pg-table-mobile-card",
		"modal-payment-success-demo",
		"pg-modal-safe-action",
		"13.1 Alur Wisatawan",
		"13.2 Alur Pengelola",
	}
	for _, needle := range expected {
		if !strings.Contains(body, needle) {
			t.Errorf("halaman /ui-kit belum memuat spesifikasi Figma 08–13: %q", needle)
		}
	}
}

func TestPaymentFailedRetryFlowFigma13(t *testing.T) {
	app, store := setupTestApp(t)
	router := app.Routes()
	cookies := loginAdminHelper(t, router, "pokdarwis", "Pokdarwis#2026")

	// 1. Buat pesanan baru melalui API
	createPayload, _ := json.Marshal(map[string]any{
		"nama_lengkap":      "Rafi Akbar",
		"email":             "rafi@contoh.id",
		"nomor_telepon":     "081234560099",
		"jenis_tiket":       "REGULER",
		"tanggal_kunjungan": time.Now().AddDate(0, 0, 2).Format("2006-01-02"),
		"jumlah_tiket":      2,
		"metode_pembayaran": "QRIS",
	})
	createReq := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewReader(createPayload))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /api/bookings = %d, harap %d", createRec.Code, http.StatusCreated)
	}
	var created struct {
		Booking models.Booking `json:"booking"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)
	code := created.Booking.KodeBooking

	// 2. Pengelola menandai pembayaran gagal -> E-Ticket tidak boleh terbit (Figma 13.1)
	failForm := url.Values{
		"status":             {string(models.StatusPembayaranGagal)},
		"catatan_pembayaran": {"Bukti transfer buram, mohon unggah ulang."},
		"redirect_to":        {"/admin/pembayaran"},
	}
	failReq := httptest.NewRequest(http.MethodPost, "/admin/pemesanan/"+code+"/status", strings.NewReader(failForm.Encode()))
	failReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		failReq.AddCookie(c)
	}
	failRec := httptest.NewRecorder()
	router.ServeHTTP(failRec, failReq)
	if failRec.Code != http.StatusSeeOther || !strings.HasPrefix(failRec.Header().Get("Location"), "/admin/pembayaran") {
		t.Fatalf("POST gagal bayar redirect = %d (%q), harap ke /admin/pembayaran", failRec.Code, failRec.Header().Get("Location"))
	}

	payFailRec := httptest.NewRecorder()
	router.ServeHTTP(payFailRec, httptest.NewRequest(http.MethodGet, "/pembayaran/"+code, nil))
	failBody := payFailRec.Body.String()
	if strings.Contains(failBody, `id="eticket-card"`) {
		t.Fatalf("E-Ticket tidak boleh terbit ketika status PEMBAYARAN_GAGAL")
	}
	for _, want := range []string{"Pembayaran Gagal", "Bukti transfer buram, mohon unggah ulang.", "Ulangi Pembayaran"} {
		if !strings.Contains(failBody, want) {
			t.Errorf("halaman pembayaran gagal tidak menampilkan %q", want)
		}
	}

	// 3. Wisatawan mengulangi pembayaran -> kembali MENUNGGU_VERIFIKASI & E-Ticket terbit kembali
	retryForm := url.Values{"metode_pembayaran": {"DANA"}}
	retryReq := httptest.NewRequest(http.MethodPost, "/pembayaran/"+code+"/konfirmasi", strings.NewReader(retryForm.Encode()))
	retryReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	retryRec := httptest.NewRecorder()
	router.ServeHTTP(retryRec, retryReq)
	if retryRec.Code != http.StatusSeeOther {
		t.Fatalf("POST ulangi pembayaran = %d, harap %d", retryRec.Code, http.StatusSeeOther)
	}

	updated, err := store.GetBookingByCode(context.Background(), code)
	if err != nil || updated.StatusPembayaran != models.StatusMenungguVerifikasi {
		t.Fatalf("status setelah ulangi pembayaran = %v, harap MENUNGGU_VERIFIKASI", updated)
	}

	// 4. Pengelola konfirmasi berhasil -> status TERKONFIRMASI -> label Pembayaran Berhasil & Tiket Aktif tampil
	okForm := url.Values{"status": {string(models.StatusTerkonfirmasi)}}
	okReq := httptest.NewRequest(http.MethodPost, "/admin/pemesanan/"+code+"/status", strings.NewReader(okForm.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		okReq.AddCookie(c)
	}
	router.ServeHTTP(httptest.NewRecorder(), okReq)

	payOkRec := httptest.NewRecorder()
	router.ServeHTTP(payOkRec, httptest.NewRequest(http.MethodGet, "/pembayaran/"+code, nil))
	okBody := payOkRec.Body.String()
	for _, want := range []string{`id="eticket-card"`, "Pembayaran Berhasil", "Tiket Aktif"} {
		if !strings.Contains(okBody, want) {
			t.Errorf("halaman e-ticket terkonfirmasi tidak memuat %q", want)
		}
	}
}

func TestAdminWorkspaceRoutesPaginationCSVVisitorsAndReviews(t *testing.T) {
	app, store := setupTestApp(t)
	router := app.Routes()

	// 1. Seluruh rute admin baru wajib diproteksi RBAC (NFR-04)
	protected := []string{
		"/admin/ringkasan",
		"/admin/pembayaran",
		"/admin/laporan",
		"/admin/ulasan",
		"/admin/pengaturan",
		"/admin/pemesanan/export.csv",
		"/admin/laporan/pengunjung.csv",
	}
	for _, path := range protected {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/admin/login") {
			t.Errorf("GET %s tanpa login = %d (%q), harap redirect /admin/login", path, rec.Code, rec.Header().Get("Location"))
		}
	}

	cookies := loginAdminHelper(t, router, "pengelola", "PuncakRatu#2026")

	// 2. Uji setiap halaman ruang kerja pengelola (Sidebar 260px + Breadcrumb + Konten)
	adminPages := map[string]string{
		"/admin/ringkasan":  "Ringkasan pengelola",
		"/admin/pemesanan":  "Data pemesanan",
		"/admin/pembayaran": "Data pembayaran",
		"/admin/laporan":    "Data pengunjung",
		"/admin/ulasan":     "Kelola ulasan pengunjung",
		"/admin/pengaturan": "Pengaturan pengelola",
	}
	for path, want := range adminPages {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, harap %d", path, rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "pg-admin-sidebar") || !strings.Contains(body, "pg-breadcrumb") || !strings.Contains(body, want) {
			t.Errorf("halaman %s tidak memuat sidebar/breadcrumb/%q", path, want)
		}
	}

	// 3. Keadaan kosong pada pencarian admin
	emptyReq := httptest.NewRequest(http.MethodGet, "/admin/pemesanan?q=TIDAK_ADA_DATA_999", nil)
	for _, c := range cookies {
		emptyReq.AddCookie(c)
	}
	emptyRec := httptest.NewRecorder()
	router.ServeHTTP(emptyRec, emptyReq)
	if !strings.Contains(emptyRec.Body.String(), "Tidak ada data yang cocok") || !strings.Contains(emptyRec.Body.String(), "Hapus filter") {
		t.Errorf("keadaan kosong tabel admin tidak menampilkan pesan standar Figma 11.3")
	}

	// 4. Ekspor CSV pemesanan dan pengunjung
	for _, csvPath := range []string{"/admin/pemesanan/export.csv", "/admin/laporan/pengunjung.csv"} {
		csvReq := httptest.NewRequest(http.MethodGet, csvPath, nil)
		for _, c := range cookies {
			csvReq.AddCookie(c)
		}
		csvRec := httptest.NewRecorder()
		router.ServeHTTP(csvRec, csvReq)
		if csvRec.Code != http.StatusOK || !strings.Contains(csvRec.Header().Get("Content-Type"), "text/csv") {
			t.Errorf("GET %s gagal: code=%d ct=%q", csvPath, csvRec.Code, csvRec.Header().Get("Content-Type"))
		}
	}

	// 5. Moderasi ulasan (sembunyikan -> tampilkan kembali -> hapus)
	reviews, err := store.ListAllReviewsAdmin(context.Background())
	if err != nil || len(reviews) == 0 {
		t.Fatalf("gagal memuat ulasan admin: %v", err)
	}
	target := reviews[0]

	hideForm := url.Values{"publish": {"0"}}
	hideReq := httptest.NewRequest(http.MethodPost, "/admin/ulasan/"+itoa64(target.ID)+"/toggle", strings.NewReader(hideForm.Encode()))
	hideReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		hideReq.AddCookie(c)
	}
	router.ServeHTTP(httptest.NewRecorder(), hideReq)

	pubCheck := httptest.NewRecorder()
	router.ServeHTTP(pubCheck, httptest.NewRequest(http.MethodGet, "/", nil))
	if strings.Contains(pubCheck.Body.String(), target.Komentar) {
		t.Errorf("ulasan yang disembunyikan masih muncul di beranda publik")
	}

	showForm := url.Values{"publish": {"1"}}
	showReq := httptest.NewRequest(http.MethodPost, "/admin/ulasan/"+itoa64(target.ID)+"/toggle", strings.NewReader(showForm.Encode()))
	showReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		showReq.AddCookie(c)
	}
	router.ServeHTTP(httptest.NewRecorder(), showReq)

	pubRestored := httptest.NewRecorder()
	router.ServeHTTP(pubRestored, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(pubRestored.Body.String(), target.Komentar) {
		t.Errorf("ulasan yang diaktifkan kembali belum tampil di beranda publik")
	}
}

func TestAdminChangePasswordAndQRISUpload(t *testing.T) {
	app, store := setupTestApp(t)
	router := app.Routes()
	cookies := loginAdminHelper(t, router, "pengelola", "PuncakRatu#2026")

	// 1. Tolak kata sandi saat ini yang salah
	wrongPw := url.Values{
		"current_password": {"SalahBanget"},
		"new_password":     {"RatuBaru#2026"},
		"confirm_password": {"RatuBaru#2026"},
	}
	wrongReq := httptest.NewRequest(http.MethodPost, "/admin/pengaturan/password", strings.NewReader(wrongPw.Encode()))
	wrongReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		wrongReq.AddCookie(c)
	}
	wrongRec := httptest.NewRecorder()
	router.ServeHTTP(wrongRec, wrongReq)
	if !strings.Contains(wrongRec.Header().Get("Location"), "galat=") {
		t.Fatalf("ubah kata sandi salah harus mengirim galat, loc=%q", wrongRec.Header().Get("Location"))
	}

	// 2. Ubah kata sandi yang valid -> sandi lama gagal, sandi baru berhasil login
	validPw := url.Values{
		"current_password": {"PuncakRatu#2026"},
		"new_password":     {"RatuBaru#2026"},
		"confirm_password": {"RatuBaru#2026"},
	}
	okReq := httptest.NewRequest(http.MethodPost, "/admin/pengaturan/password", strings.NewReader(validPw.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		okReq.AddCookie(c)
	}
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, okReq)
	if !strings.Contains(okRec.Header().Get("Location"), "sukses=") {
		t.Fatalf("ubah kata sandi valid gagal: loc=%q", okRec.Header().Get("Location"))
	}

	oldLoginForm := url.Values{"identifier": {"pengelola"}, "password": {"PuncakRatu#2026"}}
	oldLoginReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(oldLoginForm.Encode()))
	oldLoginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	oldLoginRec := httptest.NewRecorder()
	router.ServeHTTP(oldLoginRec, oldLoginReq)
	if oldLoginRec.Code != http.StatusUnauthorized {
		t.Fatalf("kata sandi lama seharusnya tidak lagi berlaku (status=%d)", oldLoginRec.Code)
	}

	_ = loginAdminHelper(t, router, "pengelola", "RatuBaru#2026")

	// 3. Tolak file non-gambar untuk QRIS resmi
	var badBuf bytes.Buffer
	badMW := multipart.NewWriter(&badBuf)
	badFW, _ := badMW.CreateFormFile("qris_image", "malicious.svg")
	_, _ = badFW.Write([]byte("<svg></svg>"))
	_ = badMW.Close()

	badQRISReq := httptest.NewRequest(http.MethodPost, "/admin/konten/qris", &badBuf)
	badQRISReq.Header.Set("Content-Type", badMW.FormDataContentType())
	for _, c := range cookies {
		badQRISReq.AddCookie(c)
	}
	badQRISRec := httptest.NewRecorder()
	router.ServeHTTP(badQRISRec, badQRISReq)
	if !strings.Contains(badQRISRec.Header().Get("Location"), "galat=") {
		t.Fatalf("unggah ekstensi SVG untuk QRIS harus ditolak")
	}

	// 4. Unggah QRIS PNG resmi -> langsung tayang di halaman pembayaran & dapat diakses via /uploads/
	var qrisBuf bytes.Buffer
	qrisMW := multipart.NewWriter(&qrisBuf)
	qrisFW, _ := qrisMW.CreateFormFile("qris_image", "qris-pokdarwis.png")
	_, _ = qrisFW.Write([]byte("\x89PNG\r\n\x1a\nfake-qris-png"))
	_ = qrisMW.Close()

	qrisReq := httptest.NewRequest(http.MethodPost, "/admin/konten/qris", &qrisBuf)
	qrisReq.Header.Set("Content-Type", qrisMW.FormDataContentType())
	for _, c := range cookies {
		qrisReq.AddCookie(c)
	}
	qrisRec := httptest.NewRecorder()
	router.ServeHTTP(qrisRec, qrisReq)
	if !strings.Contains(qrisRec.Header().Get("Location"), "sukses=") {
		t.Fatalf("unggah QRIS PNG resmi gagal: loc=%q", qrisRec.Header().Get("Location"))
	}

	dest, err := store.GetDestinationInfo(context.Background())
	if err != nil || !strings.HasPrefix(dest.QRISImageURL, "/uploads/qris-resmi-") {
		t.Fatalf("qris_image_url tidak tersimpan: %v", dest)
	}

	payRec := httptest.NewRecorder()
	router.ServeHTTP(payRec, httptest.NewRequest(http.MethodGet, "/pembayaran/PR-20261212-001", nil))
	if !strings.Contains(payRec.Body.String(), dest.QRISImageURL) {
		t.Errorf("halaman pembayaran belum memakai gambar QRIS terbaru %q", dest.QRISImageURL)
	}

	imgRec := httptest.NewRecorder()
	router.ServeHTTP(imgRec, httptest.NewRequest(http.MethodGet, dest.QRISImageURL, nil))
	if imgRec.Code != http.StatusOK {
		t.Errorf("GET %s = %d, harap 200", dest.QRISImageURL, imgRec.Code)
	}
}

func TestDatabaseBackupAndProductionConfigGuard(t *testing.T) {
	_, store := setupTestApp(t)

	// 1. Uji backup database konsisten (VACUUM INTO)
	backupPath := filepath.Join(t.TempDir(), "backup", "puncakgo-test.db")
	if err := store.BackupTo(context.Background(), backupPath); err != nil {
		t.Fatalf("BackupTo gagal: %v", err)
	}
	info, err := os.Stat(backupPath)
	if err != nil || info.Size() == 0 {
		t.Fatalf("file backup tidak terbentuk dengan benar: %v", err)
	}

	backupStore, err := database.Open(backupPath)
	if err != nil {
		t.Fatalf("gagal membuka file backup: %v", err)
	}
	defer backupStore.Close()
	counts, err := backupStore.TableCounts(context.Background())
	if err != nil || counts["bookings"] != 4 {
		t.Fatalf("isi backup tidak lengkap: counts=%v err=%v", counts, err)
	}

	// 2. Uji proteksi APP_ENV=production menolak SESSION_SECRET dev bawaan
	err = serve(config.Config{
		Address:       "127.0.0.1:0",
		DBPath:        filepath.Join(t.TempDir(), "prod.db"),
		SessionSecret: config.DefaultDevSecret,
		MigrationsDir: "db/migrations",
		AppEnv:        "production",
	})
	if err == nil || !strings.Contains(err.Error(), "SESSION_SECRET") {
		t.Fatalf("serve di mode production dengan dev secret harus ditolak, got err=%v", err)
	}
}

func TestAdminEmailUpdateAndEnvSync(t *testing.T) {
	app, _ := setupTestApp(t)
	router := app.Routes()
	cookies := loginAdminHelper(t, router, "pengelola", "PuncakRatu#2026")

	// 1. Ubah email via form pengaturan harus menolak sandi salah dan email tidak valid/duplikat
	for _, tc := range []url.Values{
		{"new_email": {"baru@contoh.id"}, "current_password": {"SalahBanget"}},
		{"new_email": {"bukan-email"}, "current_password": {"PuncakRatu#2026"}},
		{"new_email": {"pokdarwis@puncakratu.id"}, "current_password": {"PuncakRatu#2026"}},
	} {
		req := httptest.NewRequest(http.MethodPost, "/admin/pengaturan/email", strings.NewReader(tc.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if !strings.Contains(rec.Header().Get("Location"), "galat=") {
			t.Fatalf("permintaan ubah email tidak valid %v harus ditolak, loc=%q", tc, rec.Header().Get("Location"))
		}
	}

	// 2. Ubah email valid -> email baru bisa dipakai login dan email lama ditolak
	okForm := url.Values{
		"new_email":        {"AdminBaru@Contoh.ID"},
		"current_password": {"PuncakRatu#2026"},
	}
	okReq := httptest.NewRequest(http.MethodPost, "/admin/pengaturan/email", strings.NewReader(okForm.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		okReq.AddCookie(c)
	}
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, okReq)
	if !strings.Contains(okRec.Header().Get("Location"), "sukses=") {
		t.Fatalf("ubah email valid gagal: loc=%q", okRec.Header().Get("Location"))
	}

	_ = loginAdminHelper(t, router, "adminbaru@contoh.id", "PuncakRatu#2026")

	oldReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(url.Values{
		"identifier": {"pengelola@puncakratu.id"},
		"password":   {"PuncakRatu#2026"},
	}.Encode()))
	oldReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	oldRec := httptest.NewRecorder()
	router.ServeHTTP(oldRec, oldReq)
	if oldRec.Code != http.StatusUnauthorized {
		t.Fatalf("email lama seharusnya tidak lagi aktif, status=%d", oldRec.Code)
	}

	// 3. Uji SyncSeededAccountsFromEnv pada DB fresh mengganti kredensial default pengelola & pokdarwis
	_, freshStore := setupTestApp(t)
	ctx := context.Background()
	if err := freshStore.SyncSeededAccountsFromEnv(ctx, "ketua@contoh.id", "SandiEnv#2026", "koor@contoh.id", "PokdarwisEnv#26"); err != nil {
		t.Fatalf("SyncSeededAccountsFromEnv gagal: %v", err)
	}
	u, err := freshStore.FindUserByIdentifier(ctx, "ketua@contoh.id")
	if err != nil {
		t.Fatalf("user pengelola tidak tersinkron ke email env: %v", err)
	}
	if !auth.VerifyPassword(u.PasswordHash, "SandiEnv#2026") {
		t.Fatalf("password pengelola tidak tersinkron ke nilai env")
	}

	pk, err := freshStore.FindUserByIdentifier(ctx, "koor@contoh.id")
	if err != nil {
		t.Fatalf("user pokdarwis tidak tersinkron ke email env: %v", err)
	}
	if !auth.VerifyPassword(pk.PasswordHash, "PokdarwisEnv#26") {
		t.Fatalf("password pokdarwis tidak tersinkron ke nilai env")
	}

	// Setelah sandi diubah manual, pemanggilan SyncSeededAccountsFromEnv lagi tidak boleh menimpa
	customHash, err := auth.HashPassword("SandiKustom#99")
	if err != nil {
		t.Fatalf("HashPassword gagal: %v", err)
	}
	if err := freshStore.UpdateUserPassword(ctx, u.ID, customHash); err != nil {
		t.Fatalf("UpdateUserPassword gagal: %v", err)
	}
	if err := freshStore.SyncSeededAccountsFromEnv(ctx, "ketua@contoh.id", "SandiEnv#2026", "koor@contoh.id", "PokdarwisEnv#26"); err != nil {
		t.Fatalf("SyncSeededAccountsFromEnv kedua gagal: %v", err)
	}
	uAfter, err := freshStore.FindUserByIdentifier(ctx, "ketua@contoh.id")
	if err != nil || !auth.VerifyPassword(uAfter.PasswordHash, "SandiKustom#99") {
		t.Fatalf("SyncSeededAccountsFromEnv tidak boleh menimpa kata sandi kustom")
	}
}
