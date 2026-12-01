package user

import (
	"context"
	"errors"
	"strings"

	"wallet-api/internal/auth"
)

// TokenGenerator cukup satu method, sehingga mudah di-mock saat testing.
type TokenGenerator interface {
	Generate(userID int64) (string, error)
}

type Service struct {
	repo   Repository
	tokens TokenGenerator
}

func NewService(repo Repository, tokens TokenGenerator) *Service {
	return &Service{repo: repo, tokens: tokens}
}

func (s *Service) Register(ctx context.Context, name, email, password string) (User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, err
	}
	return s.repo.CreateWithWallet(ctx, strings.TrimSpace(name), normalizeEmail(email), hash)
}

// Login mengembalikan JWT kalau email dan password benar.
func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.GetByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, ErrNotFound) {
		// Pesan error sengaja disamakan dengan "password salah", supaya
		// penyerang tidak bisa menebak email mana yang terdaftar.
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	if !auth.CheckPassword(u.PasswordHash, password) {
		return "", ErrInvalidCredentials
	}
	return s.tokens.Generate(u.ID)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
