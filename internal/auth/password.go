package auth

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 10

// HashPassword mengenkripsi kata sandi menggunakan algoritma bcrypt.
func HashPassword(plain string) (string, error) {
	if len(plain) < 8 {
		return "", fmt.Errorf("kata sandi minimal 8 karakter")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("gagal mengenkripsi kata sandi: %w", err)
	}
	return string(hashed), nil
}

// VerifyPassword mencocokkan kata sandi mentah terhadap hash bcrypt yang tersimpan.
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
