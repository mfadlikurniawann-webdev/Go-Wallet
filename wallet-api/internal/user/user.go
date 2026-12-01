// Package user menangani registrasi dan login.
package user

import (
	"errors"
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // "-" = jangan pernah dikirim ke client
	CreatedAt    time.Time `json:"created_at"`
}

var (
	ErrNotFound           = errors.New("user tidak ditemukan")
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau password salah")
)
