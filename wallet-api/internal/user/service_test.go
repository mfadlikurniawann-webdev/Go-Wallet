package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"wallet-api/internal/auth"
)

// --- Mock: pengganti Repository dan TokenGenerator asli ---

type mockRepo struct{ mock.Mock }

func (m *mockRepo) CreateWithWallet(ctx context.Context, name, email, hash string) (User, error) {
	args := m.Called(ctx, name, email, hash)
	return args.Get(0).(User), args.Error(1)
}

func (m *mockRepo) GetByEmail(ctx context.Context, email string) (User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(User), args.Error(1)
}

type fakeTokens struct{}

func (fakeTokens) Generate(int64) (string, error) { return "token-palsu", nil }

// --- Test ---

func TestRegister_NormalizesEmailAndHashesPassword(t *testing.T) {
	repo := new(mockRepo)
	svc := NewService(repo, fakeTokens{})

	// mock.MatchedBy dipakai karena hash bcrypt selalu berbeda tiap kali dibuat.
	repo.On("CreateWithWallet", mock.Anything, "Budi", "budi@example.com",
		mock.MatchedBy(func(hash string) bool { return auth.CheckPassword(hash, "password123") }),
	).Return(User{ID: 1, Name: "Budi", Email: "budi@example.com"}, nil)

	u, err := svc.Register(context.Background(), "  Budi ", "  BUDI@Example.com ", "password123")

	require.NoError(t, err)
	assert.Equal(t, int64(1), u.ID)
	repo.AssertExpectations(t)
}

func TestLogin_Success(t *testing.T) {
	hash, _ := auth.HashPassword("password123")
	repo := new(mockRepo)
	repo.On("GetByEmail", mock.Anything, "budi@example.com").
		Return(User{ID: 1, PasswordHash: hash}, nil)

	token, err := NewService(repo, fakeTokens{}).Login(context.Background(), "budi@example.com", "password123")

	require.NoError(t, err)
	assert.Equal(t, "token-palsu", token)
}

func TestLogin_WrongPassword(t *testing.T) {
	hash, _ := auth.HashPassword("password123")
	repo := new(mockRepo)
	repo.On("GetByEmail", mock.Anything, "budi@example.com").
		Return(User{ID: 1, PasswordHash: hash}, nil)

	_, err := NewService(repo, fakeTokens{}).Login(context.Background(), "budi@example.com", "salah")

	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestLogin_UnknownEmail_SameErrorAsWrongPassword(t *testing.T) {
	repo := new(mockRepo)
	repo.On("GetByEmail", mock.Anything, "siapa@example.com").Return(User{}, ErrNotFound)

	_, err := NewService(repo, fakeTokens{}).Login(context.Background(), "siapa@example.com", "apa saja")

	assert.ErrorIs(t, err, ErrInvalidCredentials)
}
