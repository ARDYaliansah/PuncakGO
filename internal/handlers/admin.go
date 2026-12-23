package handlers

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"puncakGO/internal/auth"
	"puncakGO/internal/config"
	"puncakGO/internal/database"
	"puncakGO/internal/models"
)

// AdminLoginPage merender halaman login Pengelola Wisata & Pokdarwis (NFR-04).
func (a *App) AdminLoginPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if auth.UserFromContext(ctx) != nil {
		http.Redirect(w, r, "/admin/ringkasan", http.StatusSeeOther)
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

// AdminRootRedirect mengarahkan /admin ke halaman ringkasan dasbor pengelola (Figma 10.2 & 13.2).
func (a *App) AdminRootRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/admin/ringkasan", http.StatusSeeOther)
}

// AdminOverviewPage merender halaman Ringkasan Dashboard Pengelola (Figma 10.2 & 13.2).
func (a *App) AdminOverviewPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	stats, err := a.Store.GetBookingStats(ctx)
	if err != nil {
		http.Error(w, "Gagal memuat statistik dasbor.", http.StatusInternalServerError)
		return
	}
	recent, _, err := a.Store.ListBookingsPaged(ctx, database.BookingFilter{Status: "ALL"}, 1, 5)
	if err != nil {
		http.Error(w, "Gagal memuat pemesanan terbaru.", http.StatusInternalServerError)
		return
	}
	facilities, _ := a.Store.ListAllFacilitiesAdmin(ctx)
	avgRating, reviewCount, _ := a.Store.ReviewStats(ctx)

	a.renderAdminPage(w, "admin_ringkasan", PageData{
		Title:         "Ringkasan Dashboard — Pengelola PuncakGo",
		ActiveNav:     "admin-ringkasan",
		Breadcrumbs:   []BreadcrumbItem{{Label: "Ringkasan"}},
		Destination:   dest,
		Facilities:    facilities,
		ReviewAvg:     avgRating,
		ReviewCount:   reviewCount,
		CurrentUser:   auth.UserFromContext(ctx),
		BookingStats:  stats,
		AdminBookings: recent,
		Version:       a.Version,
	})
}

func parseBookingListParams(r *http.Request) (database.BookingFilter, int) {
	filter := database.BookingFilter{
		Query:  strings.TrimSpace(r.URL.Query().Get("q")),
		Status: strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status"))),
		Date:   strings.TrimSpace(r.URL.Query().Get("tanggal")),
	}
	if filter.Status == "" {
		filter.Status = "ALL"
	}
	page, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	if err != nil || page < 1 {
		page = 1
	}
	return filter, page
}

func computePageBounds(page, pageSize, total, shown int) (int, int, int) {
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if shown == 0 {
		return totalPages, 0, 0
	}
	start := (page-1)*pageSize + 1
	end := start + shown - 1
	return totalPages, start, end
}

// AdminBookingsPage merender Dashboard Pemesanan Tiket Masuk (FR-11, Figma 11.1).
func (a *App) AdminBookingsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	const pageSize = 10
	filter, page := parseBookingListParams(r)

	stats, err := a.Store.GetBookingStats(ctx)
	if err != nil {
		log.Printf("gagal hitung statistik booking: %v", err)
		http.Error(w, "Gagal memuat statistik pemesanan.", http.StatusInternalServerError)
		return
	}

	bookings, totalItems, err := a.Store.ListBookingsPaged(ctx, filter, page, pageSize)
	if err != nil {
		log.Printf("gagal memuat bookings admin: %v", err)
		http.Error(w, "Gagal memuat daftar pemesanan.", http.StatusInternalServerError)
		return
	}
	totalPages, rangeStart, rangeEnd := computePageBounds(page, pageSize, totalItems, len(bookings))

	a.renderAdminPage(w, "admin_pemesanan", PageData{
		Title:     "Data Pemesanan — Dashboard Pengelola PuncakGo",
		ActiveNav: "admin-pemesanan",
		Breadcrumbs: []BreadcrumbItem{
			{Label: "Ringkasan", Href: "/admin/ringkasan"},
			{Label: "Pemesanan", Href: "/admin/pemesanan"},
			{Label: "Data pemesanan"},
		},
		Destination:   dest,
		CurrentUser:   auth.UserFromContext(ctx),
		BookingStats:  stats,
		AdminBookings: bookings,
		BookingFilter: filter,
		Page:          page,
		PageSize:      pageSize,
		TotalPages:    totalPages,
		TotalItems:    totalItems,
		RangeStart:    rangeStart,
		RangeEnd:      rangeEnd,
		FlashSuccess:  r.URL.Query().Get("sukses"),
		FlashError:    r.URL.Query().Get("galat"),
		Version:       a.Version,
	})
}

// AdminPaymentsPage merender halaman Data Pembayaran & Verifikasi Transaksi (Figma 11.2 & 13.2).
func (a *App) AdminPaymentsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	const pageSize = 10
	filter, page := parseBookingListParams(r)

	stats, err := a.Store.GetBookingStats(ctx)
	if err != nil {
		http.Error(w, "Gagal memuat ringkasan pembayaran.", http.StatusInternalServerError)
		return
	}

	bookings, totalItems, err := a.Store.ListBookingsPaged(ctx, filter, page, pageSize)
	if err != nil {
		http.Error(w, "Gagal memuat data pembayaran.", http.StatusInternalServerError)
		return
	}
	totalPages, rangeStart, rangeEnd := computePageBounds(page, pageSize, totalItems, len(bookings))

	a.renderAdminPage(w, "admin_pembayaran", PageData{
		Title:     "Data Pembayaran — Dashboard Pengelola PuncakGo",
		ActiveNav: "admin-pembayaran",
		Breadcrumbs: []BreadcrumbItem{
			{Label: "Ringkasan", Href: "/admin/ringkasan"},
			{Label: "Pembayaran"},
		},
		Destination:   dest,
		CurrentUser:   auth.UserFromContext(ctx),
		BookingStats:  stats,
		AdminBookings: bookings,
		BookingFilter: filter,
		Page:          page,
		PageSize:      pageSize,
		TotalPages:    totalPages,
		TotalItems:    totalItems,
		RangeStart:    rangeStart,
		RangeEnd:      rangeEnd,
		FlashSuccess:  r.URL.Query().Get("sukses"),
		FlashError:    r.URL.Query().Get("galat"),
		Version:       a.Version,
	})
}

// AdminExportBookingsCSV mengekspor data pemesanan/pembayaran terfilter sebagai file CSV (Figma 10.2 "Unduh data").
func (a *App) AdminExportBookingsCSV(w http.ResponseWriter, r *http.Request) {
	filter, _ := parseBookingListParams(r)
	bookings, err := a.Store.ListBookingsFiltered(r.Context(), filter)
	if err != nil {
		http.Error(w, "Gagal mengekspor data pemesanan.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="data-pemesanan-puncakgo.csv"`)
	_, _ = w.Write([]byte("\xEF\xBB\xBF")) // UTF-8 BOM untuk kompatibilitas Excel

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"Kode Booking", "ID Transaksi", "Nama Pengunjung", "Email", "Telepon", "Tanggal Kunjungan", "Jenis Tiket", "Jumlah Tiket", "Total Harga", "Metode Pembayaran", "Status Pemesanan", "Status Pembayaran"})
	for _, b := range bookings {
		_ = cw.Write([]string{
			b.KodeBooking,
			b.KodeTransaksi,
			b.NamaLengkap,
			b.Email,
			b.NomorTelepon,
			b.TanggalKunjungan,
			b.JenisTiket,
			strconv.Itoa(b.JumlahTiket),
			strconv.Itoa(b.TotalHarga),
			b.MetodePembayaran,
			models.StatusLabel(b.StatusPembayaran),
			models.PaymentStatusLabel(b.StatusPembayaran),
		})
	}
	cw.Flush()
}

// AdminUpdateBookingStatus mengubah status pemesanan/pembayaran (TERKONFIRMASI / SELESAI / DIBATALKAN / PEMBAYARAN_GAGAL).
func (a *App) AdminUpdateBookingStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user := auth.UserFromContext(ctx)
	code := strings.TrimSpace(r.PathValue("kode"))

	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/pemesanan?galat="+url.QueryEscape("Permintaan perubahan status tidak valid."), http.StatusSeeOther)
		return
	}

	redirectTarget := safeAdminNextURL(r.FormValue("redirect_to"))
	if redirectTarget == "/admin/ringkasan" {
		redirectTarget = "/admin/pemesanan"
	}

	rawStatus := strings.ToUpper(strings.TrimSpace(r.FormValue("status")))
	allowed := map[models.BookingStatus]bool{
		models.StatusTerkonfirmasi:   true,
		models.StatusSelesai:         true,
		models.StatusDibatalkan:      true,
		models.StatusPembayaranGagal: true,
	}
	nextStatus := models.BookingStatus(rawStatus)
	if !allowed[nextStatus] {
		http.Redirect(w, r, appendQueryParam(redirectTarget, "galat", "Status tujuan tidak dikenali."), http.StatusSeeOther)
		return
	}

	paymentNote := strings.TrimSpace(r.FormValue("catatan_pembayaran"))
	if nextStatus == models.StatusPembayaranGagal && paymentNote == "" {
		paymentNote = "Pembayaran belum berhasil diverifikasi pengelola. Silakan ulangi pembayaran dan unggah bukti transfer yang jelas."
	}

	updated, err := a.Store.UpdateBookingStatus(ctx, code, nextStatus, user.UserID, paymentNote)
	if err != nil {
		log.Printf("gagal ubah status booking %s: %v", code, err)
		http.Redirect(w, r, appendQueryParam(redirectTarget, "galat", "Gagal memperbarui status pesanan "+code+"."), http.StatusSeeOther)
		return
	}

	msg := "Status pesanan " + updated.KodeBooking + " berhasil diubah menjadi " + models.StatusLabel(updated.StatusPembayaran) + "."
	http.Redirect(w, r, appendQueryParam(redirectTarget, "sukses", msg), http.StatusSeeOther)
}

func appendQueryParam(target, key, val string) string {
	sep := "?"
	if strings.Contains(target, "?") {
		sep = "&"
	}
	return target + sep + url.QueryEscape(key) + "=" + url.QueryEscape(val)
}

// AdminReportsPage merender halaman Laporan & Data Pengunjung (Figma 10.2 & 13.2).
func (a *App) AdminReportsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	stats, err := a.Store.GetBookingStats(ctx)
	if err != nil {
		http.Error(w, "Gagal memuat statistik laporan.", http.StatusInternalServerError)
		return
	}
	visitors, err := a.Store.ListVisitorsSummary(ctx, q)
	if err != nil {
		http.Error(w, "Gagal memuat data pengunjung.", http.StatusInternalServerError)
		return
	}
	avgRating, reviewCount, _ := a.Store.ReviewStats(ctx)

	a.renderAdminPage(w, "admin_laporan", PageData{
		Title:     "Laporan & Data Pengunjung — Pengelola PuncakGo",
		ActiveNav: "admin-laporan",
		Breadcrumbs: []BreadcrumbItem{
			{Label: "Ringkasan", Href: "/admin/ringkasan"},
			{Label: "Laporan & Data Pengunjung"},
		},
		Destination:  dest,
		CurrentUser:  auth.UserFromContext(ctx),
		BookingStats: stats,
		Visitors:     visitors,
		SearchQuery:  q,
		TotalItems:   len(visitors),
		ReviewAvg:    avgRating,
		ReviewCount:  reviewCount,
		Version:      a.Version,
	})
}

// AdminExportVisitorsCSV mengekspor ringkasan data pengunjung ke CSV.
func (a *App) AdminExportVisitorsCSV(w http.ResponseWriter, r *http.Request) {
	visitors, err := a.Store.ListVisitorsSummary(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")))
	if err != nil {
		http.Error(w, "Gagal mengekspor data pengunjung.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="data-pengunjung-puncakgo.csv"`)
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"Nama Pengunjung", "Email", "Nomor Telepon", "Jumlah Pesanan", "Total Tiket", "Total Transaksi Terkonfirmasi", "Kunjungan Terakhir"})
	for _, v := range visitors {
		_ = cw.Write([]string{
			v.NamaLengkap,
			v.Email,
			v.NomorTelepon,
			strconv.Itoa(v.TotalPesanan),
			strconv.Itoa(v.TotalTiket),
			strconv.Itoa(v.TotalBelanja),
			v.KunjunganTerakhir,
		})
	}
	cw.Flush()
}

// AdminReviewsPage merender manajemen ulasan pengunjung (Figma 13.2 "Mengelola ulasan pengunjung").
func (a *App) AdminReviewsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}
	reviews, err := a.Store.ListAllReviewsAdmin(ctx)
	if err != nil {
		http.Error(w, "Gagal memuat ulasan pengunjung.", http.StatusInternalServerError)
		return
	}
	avgRating, publishedCount, _ := a.Store.ReviewStats(ctx)

	a.renderAdminPage(w, "admin_ulasan", PageData{
		Title:     "Kelola Ulasan Pengunjung — Pengelola PuncakGo",
		ActiveNav: "admin-ulasan",
		Breadcrumbs: []BreadcrumbItem{
			{Label: "Ringkasan", Href: "/admin/ringkasan"},
			{Label: "Ulasan Pengunjung"},
		},
		Destination:  dest,
		Reviews:      reviews,
		ReviewAvg:    avgRating,
		ReviewCount:  publishedCount,
		TotalItems:   len(reviews),
		CurrentUser:  auth.UserFromContext(ctx),
		FlashSuccess: r.URL.Query().Get("sukses"),
		FlashError:   r.URL.Query().Get("galat"),
		Version:      a.Version,
	})
}

// AdminToggleReviewPublish menampilkan atau menyembunyikan ulasan pengunjung di situs publik.
func (a *App) AdminToggleReviewPublish(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		http.Redirect(w, r, "/admin/ulasan?galat="+url.QueryEscape("ID ulasan tidak valid."), http.StatusSeeOther)
		return
	}
	_ = r.ParseForm()
	publish := r.FormValue("publish") == "1"
	if err := a.Store.SetReviewPublished(r.Context(), id, publish); err != nil {
		http.Redirect(w, r, "/admin/ulasan?galat="+url.QueryEscape("Gagal memperbarui status ulasan."), http.StatusSeeOther)
		return
	}
	msg := "Ulasan disembunyikan dari halaman publik."
	if publish {
		msg = "Ulasan ditampilkan kembali di halaman publik."
	}
	http.Redirect(w, r, "/admin/ulasan?sukses="+url.QueryEscape(msg), http.StatusSeeOther)
}

// AdminDeleteReview menghapus ulasan pengunjung setelah konfirmasi modal danger.
func (a *App) AdminDeleteReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		http.Redirect(w, r, "/admin/ulasan?galat="+url.QueryEscape("ID ulasan tidak valid."), http.StatusSeeOther)
		return
	}
	if err := a.Store.DeleteReview(r.Context(), id); err != nil {
		http.Redirect(w, r, "/admin/ulasan?galat="+url.QueryEscape("Gagal menghapus ulasan."), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/ulasan?sukses="+url.QueryEscape("Ulasan berhasil dihapus."), http.StatusSeeOther)
}

// AdminSettingsPage merender halaman Pengaturan Pengelola & Kanal Pembayaran (Figma 10.2).
func (a *App) AdminSettingsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	dest, err := a.Store.GetDestinationInfo(ctx)
	if err != nil {
		http.Error(w, "Data destinasi belum tersedia.", http.StatusInternalServerError)
		return
	}
	users, err := a.Store.ListUsersAdmin(ctx)
	if err != nil {
		http.Error(w, "Gagal memuat daftar akun pengelola.", http.StatusInternalServerError)
		return
	}

	cfg := config.Load()
	var configWarning string
	if cfg.IsDefaultSecret() {
		configWarning = "SESSION_SECRET masih menggunakan nilai pengembangan bawaan. Tetapkan SESSION_SECRET di environment server produksi."
	}

	currentUser := auth.UserFromContext(ctx)
	currentEmail := ""
	if currentUser != nil {
		for _, u := range users {
			if u.ID == currentUser.UserID {
				currentEmail = u.Email
				break
			}
		}
	}

	a.renderAdminPage(w, "admin_pengaturan", PageData{
		Title:     "Pengaturan Sistem — Pengelola PuncakGo",
		ActiveNav: "admin-pengaturan",
		Breadcrumbs: []BreadcrumbItem{
			{Label: "Ringkasan", Href: "/admin/ringkasan"},
			{Label: "Pengaturan"},
		},
		Destination:      dest,
		AdminUsers:       users,
		ConfigWarning:    configWarning,
		FlashSuccess:     r.URL.Query().Get("sukses"),
		FlashError:       r.URL.Query().Get("galat"),
		CurrentUser:      currentUser,
		CurrentUserEmail: currentEmail,
		Version:          a.Version,
	})
}

// AdminUpdateEmail memproses perubahan email masuk akun Pengelola Wisata / Pokdarwis yang sedang masuk.
func (a *App) AdminUpdateEmail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sessionUser := auth.UserFromContext(ctx)
	if sessionUser == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Formulir ubah email tidak valid."), http.StatusSeeOther)
		return
	}

	newEmail := strings.TrimSpace(r.FormValue("new_email"))
	currentPw := r.FormValue("current_password")
	if newEmail == "" {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Kesalahan: Alamat email baru wajib diisi."), http.StatusSeeOther)
		return
	}

	user, err := a.Store.FindUserByID(ctx, sessionUser.UserID)
	if err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Akun pengguna tidak ditemukan."), http.StatusSeeOther)
		return
	}
	if !auth.VerifyPassword(user.PasswordHash, currentPw) {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Kesalahan: Kata sandi saat ini tidak sesuai."), http.StatusSeeOther)
		return
	}

	if err := a.Store.UpdateUserEmail(ctx, user.ID, newEmail); err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Kesalahan: "+err.Error()+"."), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/pengaturan?sukses="+url.QueryEscape("Email akun "+user.Username+" berhasil diperbarui menjadi "+strings.ToLower(newEmail)+"."), http.StatusSeeOther)
}

// AdminUpdatePassword memproses perubahan kata sandi akun Pengelola Wisata / Pokdarwis yang sedang masuk.
func (a *App) AdminUpdatePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sessionUser := auth.UserFromContext(ctx)
	if sessionUser == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Formulir ubah kata sandi tidak valid."), http.StatusSeeOther)
		return
	}

	currentPw := r.FormValue("current_password")
	newPw := r.FormValue("new_password")
	confirmPw := r.FormValue("confirm_password")

	if len([]rune(newPw)) < 8 {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Kesalahan: Kata sandi baru minimal 8 karakter."), http.StatusSeeOther)
		return
	}
	if newPw != confirmPw {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Kesalahan: Konfirmasi kata sandi baru tidak cocok."), http.StatusSeeOther)
		return
	}

	user, err := a.Store.FindUserByID(ctx, sessionUser.UserID)
	if err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Akun pengguna tidak ditemukan."), http.StatusSeeOther)
		return
	}
	if !auth.VerifyPassword(user.PasswordHash, currentPw) {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Kesalahan: Kata sandi saat ini tidak sesuai."), http.StatusSeeOther)
		return
	}

	newHash, err := auth.HashPassword(newPw)
	if err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Gagal mengenkripsi kata sandi baru."), http.StatusSeeOther)
		return
	}
	if err := a.Store.UpdateUserPassword(ctx, user.ID, newHash); err != nil {
		http.Redirect(w, r, "/admin/pengaturan?galat="+url.QueryEscape("Gagal menyimpan kata sandi baru."), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/pengaturan?sukses="+url.QueryEscape("Kata sandi akun "+user.Username+" berhasil diperbarui."), http.StatusSeeOther)
}

// AdminUploadQRIS mengunggah gambar QRIS resmi (JPG/PNG/WEBP, maks 5 MB) dan memperbarui halaman pembayaran wisatawan.
func (a *App) AdminUploadQRIS(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Kesalahan: Ukuran gambar QRIS maksimal 5 MB."), http.StatusSeeOther)
		return
	}

	file, header, err := r.FormFile("qris_image")
	if err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Pilih file gambar QRIS terlebih dahulu (JPG, PNG, atau WEBP)."), http.StatusSeeOther)
		return
	}
	defer file.Close()

	savedURL, err := a.saveUploadedImage("qris-resmi", header.Filename, file)
	if err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}

	if err := a.Store.UpdateDestinationQRISImage(ctx, savedURL); err != nil {
		http.Redirect(w, r, "/admin/konten?galat="+url.QueryEscape("Gagal menyimpan path gambar QRIS resmi."), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/konten?sukses="+url.QueryEscape("Gambar QRIS resmi berhasil diperbarui dan langsung tampil di halaman pembayaran wisatawan."), http.StatusSeeOther)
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
		Title:     "Kelola Informasi & Fasilitas — Dashboard Pengelola PuncakGo",
		ActiveNav: "admin-konten",
		Breadcrumbs: []BreadcrumbItem{
			{Label: "Ringkasan", Href: "/admin/ringkasan"},
			{Label: "Informasi Wisata"},
		},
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
	return "/admin/ringkasan"
}

func fallbackString(val, fallback string) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}
