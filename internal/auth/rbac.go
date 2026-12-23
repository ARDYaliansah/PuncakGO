package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"puncakGO/internal/models"
)

const (
	SessionCookieName = "puncakgo_session"
	sessionDuration   = 12 * time.Hour
)

type contextKey string

const userContextKey contextKey = "puncakgo_session_user"

// SessionUser menyimpan klaim sesi pengguna terautentikasi (Pengelola Wisata / Pokdarwis).
type SessionUser struct {
	UserID      int64       `json:"user_id"`
	Username    string      `json:"username"`
	NamaLengkap string      `json:"nama_lengkap"`
	Role        models.Role `json:"role"`
	ExpiresAt   int64       `json:"exp"`
}

// Manager mengelola penandatanganan token sesi dan otorisasi RBAC (NFR-04).
type Manager struct {
	secret       []byte
	cookieSecure bool
}

// NewManager membuat instance RBAC & Session Manager.
func NewManager(secret string, cookieSecure ...bool) *Manager {
	secure := false
	if len(cookieSecure) > 0 {
		secure = cookieSecure[0]
	}
	return &Manager{secret: []byte(secret), cookieSecure: secure}
}

// SignToken menandatangani payload sesi dengan HMAC-SHA256.
func (m *Manager) SignToken(user SessionUser) (string, error) {
	if user.ExpiresAt == 0 {
		user.ExpiresAt = time.Now().Add(sessionDuration).Unix()
	}
	payloadBytes, err := json.Marshal(user)
	if err != nil {
		return "", err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	sig := m.computeSignature(encodedPayload)
	return encodedPayload + "." + sig, nil
}

// VerifyToken memverifikasi integritas dan masa berlaku token sesi.
func (m *Manager) VerifyToken(token string) (*SessionUser, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, errors.New("format token tidak valid")
	}
	expectedSig := m.computeSignature(parts[0])
	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return nil, errors.New("tanda tangan token tidak sah")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("payload token rusak")
	}
	var user SessionUser
	if err := json.Unmarshal(payloadBytes, &user); err != nil {
		return nil, errors.New("isi token tidak valid")
	}
	if time.Now().Unix() > user.ExpiresAt {
		return nil, errors.New("sesi telah kedaluwarsa")
	}
	return &user, nil
}

// SetSessionCookie menulis cookie sesi HttpOnly yang aman.
func (m *Manager) SetSessionCookie(w http.ResponseWriter, u *models.User) error {
	token, err := m.SignToken(SessionUser{
		UserID:      u.ID,
		Username:    u.Username,
		NamaLengkap: u.NamaLengkap,
		Role:        u.Role,
		ExpiresAt:   time.Now().Add(sessionDuration).Unix(),
	})
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionDuration.Seconds()),
	})
	return nil
}

// ClearSessionCookie menghapus cookie sesi saat keluar.
func (m *Manager) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// AttachSession menyisipkan data pengguna ke context jika cookie sesi valid.
func (m *Manager) AttachSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err == nil && cookie.Value != "" {
			if user, verifyErr := m.VerifyToken(cookie.Value); verifyErr == nil {
				ctx := ContextWithUser(r.Context(), user)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireRoles menegakkan kontrol akses berbasis peran (NFR-04: Wisatawan vs Pengelola Wisata / Pokdarwis).
func (m *Manager) RequireRoles(allowed ...models.Role) func(http.Handler) http.Handler {
	allowedSet := make(map[models.Role]struct{}, len(allowed))
	for _, role := range allowed {
		allowedSet[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := UserFromContext(r.Context())
			if user == nil {
				writeAuthError(w, http.StatusUnauthorized, "Akses ditolak. Silakan masuk sebagai Pengelola Wisata atau Pokdarwis.")
				return
			}
			if _, ok := allowedSet[user.Role]; !ok {
				writeAuthError(w, http.StatusForbidden, "Peran akun Anda tidak memiliki kewenangan untuk mengakses sumber daya ini.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRolesHTML menegakkan kontrol akses RBAC untuk halaman HTML /admin/* (NFR-04).
// Pengunjung yang belum masuk langsung diarahkan ke halaman login pengelola.
func (m *Manager) RequireRolesHTML(loginPath string, allowed ...models.Role) func(http.Handler) http.Handler {
	allowedSet := make(map[models.Role]struct{}, len(allowed))
	for _, role := range allowed {
		allowedSet[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := UserFromContext(r.Context())
			if user == nil {
				target := loginPath
				if r.URL.Path != "" && r.URL.Path != loginPath {
					target += "?next=" + url.QueryEscape(r.URL.RequestURI())
				}
				http.Redirect(w, r, target, http.StatusSeeOther)
				return
			}
			if _, ok := allowedSet[user.Role]; !ok {
				http.Error(w, "Akses ditolak: peran akun Anda tidak memiliki kewenangan.", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ContextWithUser menambahkan SessionUser ke context request.
func ContextWithUser(ctx context.Context, user *SessionUser) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext mengambil SessionUser dari context request (nil jika Wisatawan/tamu).
func UserFromContext(ctx context.Context) *SessionUser {
	user, _ := ctx.Value(userContextKey).(*SessionUser)
	return user
}

func (m *Manager) computeSignature(encodedPayload string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(encodedPayload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":   http.StatusText(status),
		"message": message,
	})
}
