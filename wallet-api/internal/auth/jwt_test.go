package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToken_GenerateAndParse(t *testing.T) {
	tm := NewTokenManager("rahasia", time.Hour)

	token, err := tm.Generate(42)
	require.NoError(t, err)

	userID, err := tm.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, int64(42), userID)
}

func TestToken_WrongSecret(t *testing.T) {
	token, err := NewTokenManager("rahasia-a", time.Hour).Generate(1)
	require.NoError(t, err)

	_, err = NewTokenManager("rahasia-b", time.Hour).Parse(token)
	assert.Error(t, err, "token yang ditandatangani secret lain harus ditolak")
}

func TestToken_Expired(t *testing.T) {
	tm := NewTokenManager("rahasia", -time.Minute) // langsung kedaluwarsa

	token, err := tm.Generate(1)
	require.NoError(t, err)

	_, err = tm.Parse(token)
	assert.Error(t, err)
}

func TestPassword(t *testing.T) {
	hash, err := HashPassword("password123")
	require.NoError(t, err)

	assert.NotEqual(t, "password123", hash, "password tidak boleh disimpan apa adanya")
	assert.True(t, CheckPassword(hash, "password123"))
	assert.False(t, CheckPassword(hash, "salah"))
}
