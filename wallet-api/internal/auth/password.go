package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword mengubah password menjadi hash bcrypt.
// Password asli TIDAK PERNAH disimpan di database.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// CheckPassword mengecek apakah password cocok dengan hash yang tersimpan.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
