package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"puncakGO/internal/auth"
	"puncakGO/internal/database"
	"puncakGO/internal/models"
)

// App membungkus dependensi HTTP server PuncakGo.
type App struct {
	Store      *database.Store
	Auth       *auth.Manager
	Pages      map[string]*template.Template
	AdminPages map[string]*template.Template
	StaticDir  string
	UploadsDir string
	Version    string
}

// New menginisialisasi handler dan mem-parsing template HTML publik dan dashboard admin.
func New(store *database.Store, authMgr *auth.Manager, templatesDir, staticDir, version string) (*App, error) {
	funcMap := template.FuncMap{
		"formatRupiah":        models.FormatRupiah,
		"categoryLabel":       models.CategoryLabel,
		"statusLabel":         models.StatusLabel,
		"facilityFilterGroup": FacilityFilterGroup,
		"urlEscape":           url.QueryEscape,
		"roleLabel": func(role models.Role) string {
			switch role {
			case models.RolePengelolaWisata:
				return "Pengelola Wisata"
			case models.RolePokdarwis:
				return "Pokdarwis"
			default:
				return string(role)
			}
		},
		"formatFloat1": func(v float64) string {
			return fmt.Sprintf("%.1f", v)
		},
		"statusBadgeClass": func(status models.BookingStatus) string {
			switch status {
			case models.StatusMenungguBayar, models.StatusMenungguVerifikasi:
				return "pg-badge--warning"
			case models.StatusTerkonfirmasi:
				return "pg-badge--success"
			case models.StatusDibatalkan, models.StatusPembayaranGagal:
				return "pg-badge--danger"
			default:
				return "pg-badge--neutral"
			}
		},
		"paymentStatusLabel": models.PaymentStatusLabel,
		"paymentBadgeClass": func(status models.BookingStatus) string {
			switch status {
			case models.StatusTerkonfirmasi, models.StatusSelesai:
				return "pg-badge--success"
			case models.StatusPembayaranGagal, models.StatusDibatalkan:
				return "pg-badge--danger"
			default:
				return "pg-badge--warning"
			}
		},
		"ticketStatusLabel": models.TicketStatusLabel,
		"ticketBadgeClass": func(status models.BookingStatus) string {
			switch status {
			case models.StatusTerkonfirmasi:
				return "pg-badge--information"
			case models.StatusMenungguVerifikasi:
				return "pg-badge--warning"
			case models.StatusPembayaranGagal, models.StatusDibatalkan:
				return "pg-badge--danger"
			default:
				return "pg-badge--neutral"
			}
		},
		"badgeIcon": func(badgeClass string) template.HTML {
			switch {
			case strings.Contains(badgeClass, "warning"):
				return template.HTML(`<svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2"/><path d="M12 7v5l3 2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
			case strings.Contains(badgeClass, "danger"), strings.Contains(badgeClass, "neutral"):
				return template.HTML(`<svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2"/><path d="m15 9-6 6M9 9l6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>`)
			default:
				return template.HTML(`<svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2"/><path d="m8.5 12.5 2.2 2.2 4.8-5.2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
			}
		},
		"initials": func(name string) string {
			parts := strings.Fields(strings.TrimSpace(name))
			if len(parts) == 0 {
				return "PG"
			}
			if len(parts) == 1 {
				r := []rune(parts[0])
				if len(r) >= 2 {
					return strings.ToUpper(string(r[:2]))
				}
				return strings.ToUpper(string(r))
			}
			r1 := []rune(parts[0])
			r2 := []rune(parts[1])
			return strings.ToUpper(string(r1[:1]) + string(r2[:1]))
		},
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"seq": func(from, to int) []int {
			if to < from {
				return nil
			}
			out := make([]int, 0, to-from+1)
			for i := from; i <= to; i++ {
				out = append(out, i)
			}
			return out
		},
		"hasETicket": func(status models.BookingStatus) bool {
			return status == models.StatusMenungguVerifikasi ||
				status == models.StatusTerkonfirmasi ||
				status == models.StatusSelesai
		},
		"ewalletByProvider": func(accounts []models.EWalletAccount, provider string) models.EWalletAccount {
			for _, acc := range accounts {
				if strings.EqualFold(acc.Provider, provider) {
					return acc
				}
			}
			return models.EWalletAccount{Provider: provider}
		},
		"stars": func(rating int) string {
			if rating < 0 {
				rating = 0
			}
			if rating > 5 {
				rating = 5
			}
			return strings.Repeat("★", rating) + strings.Repeat("☆", 5-rating)
		},
	}

	sharedFiles := []string{
		filepath.Join(templatesDir, "layout.html"),
		filepath.Join(templatesDir, "components.html"),
	}

	pageFiles := map[string]string{
		"home":        filepath.Join(templatesDir, "home.html"),
		"pesan":       filepath.Join(templatesDir, "pesan.html"),
		"pembayaran":  filepath.Join(templatesDir, "pembayaran.html"),
		"cek_pesanan": filepath.Join(templatesDir, "cek_pesanan.html"),
		"uikit":       filepath.Join(templatesDir, "uikit.html"),
		"admin_login": filepath.Join(templatesDir, "admin_login.html"),
	}

	pages := make(map[string]*template.Template, len(pageFiles))
	for name, pagePath := range pageFiles {
		files := append(append([]string{}, sharedFiles...), pagePath)
		tmpl, err := template.New("layout.html").Funcs(funcMap).ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf("parse template halaman %s: %w", name, err)
		}
		pages[name] = tmpl
	}

	adminShared := []string{
		filepath.Join(templatesDir, "admin_layout.html"),
	}
	adminPageFiles := map[string]string{
		"admin_ringkasan":  filepath.Join(templatesDir, "admin_ringkasan.html"),
		"admin_pemesanan":  filepath.Join(templatesDir, "admin_pemesanan.html"),
		"admin_pembayaran": filepath.Join(templatesDir, "admin_pembayaran.html"),
		"admin_laporan":    filepath.Join(templatesDir, "admin_laporan.html"),
		"admin_ulasan":     filepath.Join(templatesDir, "admin_ulasan.html"),
		"admin_pengaturan": filepath.Join(templatesDir, "admin_pengaturan.html"),
		"admin_konten":     filepath.Join(templatesDir, "admin_konten.html"),
	}
	adminPages := make(map[string]*template.Template, len(adminPageFiles))
	for name, pagePath := range adminPageFiles {
		files := append(append([]string{}, adminShared...), pagePath)
		tmpl, err := template.New("admin_layout.html").Funcs(funcMap).ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf("parse template admin %s: %w", name, err)
		}
		adminPages[name] = tmpl
	}

	return &App{
		Store:      store,
		Auth:       authMgr,
		Pages:      pages,
		AdminPages: adminPages,
		StaticDir:  staticDir,
		UploadsDir: "data/uploads",
		Version:    version,
	}, nil
}

// Routes mendaftarkan seluruh rute publik (Wisatawan) dan rute terproteksi RBAC (Pengelola / Pokdarwis).
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()

	// Aset statis dengan header cache untuk performa muat cepat (NFR-03)
	fileServer := http.FileServer(http.Dir(a.StaticDir))
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheControlMiddleware(fileServer)))
	mux.HandleFunc("GET /uploads/{filename}", a.ServeUpload)

	// Halaman publik Wisatawan (FR-01 s.d. FR-10) & Showcase Komponen UI
	mux.HandleFunc("GET /", a.Home)
	mux.HandleFunc("GET /pesan", a.BookingPage)
	mux.HandleFunc("POST /pesan", a.CreateBookingForm)
	mux.HandleFunc("GET /pembayaran/{kode}", a.PaymentPage)
	mux.HandleFunc("POST /pembayaran/{kode}/konfirmasi", a.ConfirmPayment)
	mux.HandleFunc("GET /cek-pesanan", a.LookupBookingPage)
	mux.HandleFunc("POST /ulasan", a.CreateReviewForm)
	mux.HandleFunc("GET /ui-kit", a.UIKit)
	mux.HandleFunc("GET /health", a.Health)

	// Autentikasi HTML Pengelola Wisata & Pokdarwis (NFR-04)
	mux.HandleFunc("GET /admin/login", a.AdminLoginPage)
	mux.HandleFunc("POST /admin/login", a.AdminLoginSubmit)
	mux.HandleFunc("POST /admin/logout", a.AdminLogout)

	// Rute Dashboard Admin terproteksi RBAC HTML (FR-11, FR-12, NFR-04, Figma 10–13)
	adminHTMLGuard := a.Auth.RequireRolesHTML("/admin/login", models.RolePengelolaWisata, models.RolePokdarwis)
	mux.Handle("GET /admin", adminHTMLGuard(http.HandlerFunc(a.AdminRootRedirect)))
	mux.Handle("GET /admin/", adminHTMLGuard(http.HandlerFunc(a.AdminRootRedirect)))
	mux.Handle("GET /admin/ringkasan", adminHTMLGuard(http.HandlerFunc(a.AdminOverviewPage)))
	mux.Handle("GET /admin/pemesanan", adminHTMLGuard(http.HandlerFunc(a.AdminBookingsPage)))
	mux.Handle("GET /admin/pemesanan/export.csv", adminHTMLGuard(http.HandlerFunc(a.AdminExportBookingsCSV)))
	mux.Handle("POST /admin/pemesanan/{kode}/status", adminHTMLGuard(http.HandlerFunc(a.AdminUpdateBookingStatus)))
	mux.Handle("GET /admin/pembayaran", adminHTMLGuard(http.HandlerFunc(a.AdminPaymentsPage)))
	mux.Handle("GET /admin/laporan", adminHTMLGuard(http.HandlerFunc(a.AdminReportsPage)))
	mux.Handle("GET /admin/laporan/pengunjung.csv", adminHTMLGuard(http.HandlerFunc(a.AdminExportVisitorsCSV)))
	mux.Handle("GET /admin/ulasan", adminHTMLGuard(http.HandlerFunc(a.AdminReviewsPage)))
	mux.Handle("POST /admin/ulasan/{id}/toggle", adminHTMLGuard(http.HandlerFunc(a.AdminToggleReviewPublish)))
	mux.Handle("POST /admin/ulasan/{id}/hapus", adminHTMLGuard(http.HandlerFunc(a.AdminDeleteReview)))
	mux.Handle("GET /admin/pengaturan", adminHTMLGuard(http.HandlerFunc(a.AdminSettingsPage)))
	mux.Handle("POST /admin/pengaturan/email", adminHTMLGuard(http.HandlerFunc(a.AdminUpdateEmail)))
	mux.Handle("POST /admin/pengaturan/password", adminHTMLGuard(http.HandlerFunc(a.AdminUpdatePassword)))
	mux.Handle("GET /admin/konten", adminHTMLGuard(http.HandlerFunc(a.AdminContentPage)))
	mux.Handle("POST /admin/konten/destinasi", adminHTMLGuard(http.HandlerFunc(a.AdminUpdateDestination)))
	mux.Handle("POST /admin/konten/qris", adminHTMLGuard(http.HandlerFunc(a.AdminUploadQRIS)))
	mux.Handle("POST /admin/konten/fasilitas", adminHTMLGuard(http.HandlerFunc(a.AdminCreateFacility)))
	mux.Handle("POST /admin/konten/fasilitas/{id}/edit", adminHTMLGuard(http.HandlerFunc(a.AdminUpdateFacility)))
	mux.Handle("POST /admin/konten/fasilitas/{id}/hapus", adminHTMLGuard(http.HandlerFunc(a.AdminDeleteFacility)))

	// API publik Wisatawan (FR-01 s.d. FR-10)
	mux.HandleFunc("GET /api/destination", a.APIDestination)
	mux.HandleFunc("GET /api/facilities", a.APIFacilities)
	mux.HandleFunc("GET /api/reviews", a.APIReviews)
	mux.HandleFunc("POST /api/reviews", a.APICreateReview)
	mux.HandleFunc("POST /api/bookings", a.APICreateBooking)
	mux.HandleFunc("GET /api/bookings/{kode}/qr.svg", a.BookingQRCodeSVG)

	// API Autentikasi Pengelola & Pokdarwis (NFR-04)
	mux.HandleFunc("POST /api/auth/login", a.APILogin)
	mux.HandleFunc("POST /api/auth/logout", a.APILogout)
	mux.HandleFunc("GET /api/auth/me", a.APIMe)

	// API terproteksi RBAC — hanya Pengelola Wisata & Pokdarwis (FR-11, NFR-04)
	adminAPIGuard := a.Auth.RequireRoles(models.RolePengelolaWisata, models.RolePokdarwis)
	mux.Handle("GET /api/admin/bookings", adminAPIGuard(http.HandlerFunc(a.APIAdminBookings)))

	return a.Auth.AttachSession(securityHeadersMiddleware(mux))
}

// BreadcrumbItem merepresentasikan satu langkah pada jejak halaman (Figma 10.2).
type BreadcrumbItem struct {
	Label string
	Href  string
}

// PageData menyimpan data tampilan halaman HTML PuncakGo (publik & admin).
type PageData struct {
	Title           string
	ActiveNav       string
	Breadcrumbs     []BreadcrumbItem
	Destination     *models.DestinationInfo
	Facilities      []models.Facility
	Reviews         []models.Review
	AdminUsers      []models.User
	Visitors        []models.VisitorSummary
	ReviewAvg       float64
	ReviewCount     int
	Booking         *models.Booking
	BookingForm     BookingFormInput
	FormErrors      map[string]string
	SearchQuery     string
	SearchResults   []models.Booking
	BookingStats    database.BookingStats
	AdminBookings   []models.Booking
	BookingFilter   database.BookingFilter
	Page            int
	PageSize        int
	TotalPages      int
	TotalItems      int
	RangeStart      int
	RangeEnd        int
	LoginIdentifier string
	NextURL         string
	TodayISO        string
	FlashSuccess    string
	FlashError      string
	WhatsAppText    string
	ConfigWarning    string
	CurrentUser      *auth.SessionUser
	CurrentUserEmail string
	Version          string
}

// Home merender halaman utama Wisata Desa Puncak Ratu (FR-01–FR-04, FR-09, FR-10).
func (a *App) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		log.Printf("gagal memuat destination_info: %v", err)
		http.Error(w, "Data destinasi belum tersedia. Jalankan migrasi dan seed terlebih dahulu.", http.StatusInternalServerError)
		return
	}

	facilities, err := a.Store.ListFacilities(ctx)
	if err != nil {
		log.Printf("gagal memuat facilities: %v", err)
		http.Error(w, "Gagal memuat data fasilitas wisata.", http.StatusInternalServerError)
		return
	}

	reviews, err := a.Store.ListReviews(ctx, 12)
	if err != nil {
		log.Printf("gagal memuat reviews: %v", err)
		http.Error(w, "Gagal memuat ulasan wisatawan.", http.StatusInternalServerError)
		return
	}

	avgRating, totalReviews, _ := a.Store.ReviewStats(ctx)

	var flashSuccess, flashError string
	if r.URL.Query().Get("ulasan") == "terkirim" {
		flashSuccess = "Terima kasih! Ulasan pengalaman wisata Anda berhasil dikirim."
	}
	if errCode := r.URL.Query().Get("review_err"); errCode != "" {
		flashError = reviewErrorText(errCode)
	}

	data := PageData{
		Title:        "PuncakGo — Sistem Informasi & Reservasi Wisata Desa Puncak Ratu",
		ActiveNav:    "home",
		Destination:  dest,
		Facilities:   facilities,
		Reviews:      reviews,
		ReviewAvg:    avgRating,
		ReviewCount:  totalReviews,
		TodayISO:     time.Now().Format("2006-01-02"),
		FlashSuccess: flashSuccess,
		FlashError:   flashError,
		WhatsAppText: "Halo Pengelola Wisata Puncak Ratu, saya ingin bertanya informasi kunjungan dan pemesanan tiket.",
		CurrentUser:  auth.UserFromContext(ctx),
		Version:      a.Version,
	}

	a.renderPage(w, "home", data)
}

// UIKit merender halaman showcase pustaka komponen UI inti PuncakGo (Tahap 2).
func (a *App) UIKit(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		log.Printf("gagal memuat destination_info untuk ui-kit: %v", err)
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Title:        "Komponen UI — PuncakGo Design System",
		ActiveNav:    "uikit",
		Destination:  dest,
		WhatsAppText: "Halo Pengelola Wisata Puncak Ratu, saya ingin bertanya tentang kunjungan wisata.",
		CurrentUser:  auth.UserFromContext(ctx),
		Version:      a.Version,
	}

	a.renderPage(w, "uikit", data)
}

func (a *App) renderPage(w http.ResponseWriter, pageName string, data PageData) {
	tmpl, ok := a.Pages[pageName]
	if !ok {
		http.Error(w, "Template halaman tidak ditemukan.", http.StatusInternalServerError)
		return
	}
	if data.WhatsAppText == "" {
		data.WhatsAppText = "Halo Pengelola Wisata Puncak Ratu, saya ingin bertanya tentang kunjungan."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout.html", data); err != nil {
		log.Printf("render template %s: %v", pageName, err)
	}
}

func (a *App) renderAdminPage(w http.ResponseWriter, pageName string, data PageData) {
	tmpl, ok := a.AdminPages[pageName]
	if !ok {
		http.Error(w, "Template admin tidak ditemukan.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "admin_layout.html", data); err != nil {
		log.Printf("render admin template %s: %v", pageName, err)
	}
}

// Health memeriksa ketersediaan server dan koneksi database SQLite.
func (a *App) Health(w http.ResponseWriter, r *http.Request) {
	counts, err := a.Store.TableCounts(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status":  "degraded",
			"version": a.Version,
			"error":   "koneksi database bermasalah",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"service":  "PuncakGo",
		"version":  a.Version,
		"database": counts,
	})
}

// APIDestination mengembalikan profil wisata, tiket, jam operasional, lokasi, WA, dan QRIS/e-wallet.
func (a *App) APIDestination(w http.ResponseWriter, r *http.Request) {
	dest, err := a.Store.GetDestinationInfo(r.Context())
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Informasi destinasi belum tersedia."})
		return
	}
	writeJSON(w, http.StatusOK, dest)
}

// APIFacilities mengembalikan daftar daya tarik, fasilitas, kuliner, dan produk UMKM.
func (a *App) APIFacilities(w http.ResponseWriter, r *http.Request) {
	items, err := a.Store.ListFacilities(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal memuat fasilitas."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "total": len(items)})
}

// APIReviews mengembalikan daftar ulasan pelanggan.
func (a *App) APIReviews(w http.ResponseWriter, r *http.Request) {
	items, err := a.Store.ListReviews(r.Context(), 20)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal memuat ulasan."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items, "total": len(items)})
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

// APILogin memverifikasi kredensial Pengelola Wisata / Pokdarwis dan menerbitkan sesi RBAC.
func (a *App) APILogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Format permintaan tidak valid."})
		return
	}

	req.Identifier = strings.TrimSpace(req.Identifier)
	if req.Identifier == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Lengkapi email/username dan kata sandi."})
		return
	}

	user, err := a.Store.FindUserByIdentifier(r.Context(), req.Identifier)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Email/username atau kata sandi tidak sesuai."})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal memeriksa kredensial."})
		return
	}

	if !auth.VerifyPassword(user.PasswordHash, req.Password) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Email/username atau kata sandi tidak sesuai."})
		return
	}

	if err := a.Auth.SetSessionCookie(w, user); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal membuat sesi masuk."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Berhasil masuk.",
		"user": map[string]any{
			"id":           user.ID,
			"nama_lengkap": user.NamaLengkap,
			"email":        user.Email,
			"username":     user.Username,
			"role":         user.Role,
			"jabatan":      user.Jabatan,
		},
	})
}

// APILogout menghapus sesi pengguna.
func (a *App) APILogout(w http.ResponseWriter, r *http.Request) {
	a.Auth.ClearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Anda telah keluar."})
}

// APIMe menampilkan peran aktor aktif saat ini (WISATAWAN jika belum masuk).
func (a *App) APIMe(w http.ResponseWriter, r *http.Request) {
	user := auth.UserFromContext(r.Context())
	if user == nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"authenticated": false,
			"role":          models.RoleWisatawan,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"user":          user,
	})
}

// APIAdminBookings menampilkan daftar reservasi hanya untuk Pengelola Wisata / Pokdarwis (NFR-04).
func (a *App) APIAdminBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := a.Store.ListBookings(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Gagal memuat daftar pemesanan."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data":  bookings,
		"total": len(bookings),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func cacheControlMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		next.ServeHTTP(w, r)
	})
}
