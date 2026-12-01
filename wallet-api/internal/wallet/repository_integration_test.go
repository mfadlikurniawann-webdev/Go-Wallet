package wallet

// Integration test: memakai PostgreSQL sungguhan untuk membuktikan bahwa
// transfer aman dari race condition dan deadlock.
//
// Cara menjalankan (Postgres harus sudah jalan, lihat README):
//
//	PowerShell: $env:TEST_DATABASE_URL="postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable"; go test ./... -v
//
// Kalau TEST_DATABASE_URL kosong, test ini otomatis di-skip.

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL kosong, integration test dilewati")
	}
	pool, err := pgxpool.New(context.Background(), url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func createTestWallet(t *testing.T, pool *pgxpool.Pool, balance int64) int64 {
	t.Helper()
	ctx := context.Background()
	email := fmt.Sprintf("test-%d@example.com", rand.Int64())

	var userID, walletID int64
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash) VALUES ('Test', $1, 'x') RETURNING id`, email,
	).Scan(&userID))
	require.NoError(t, pool.QueryRow(ctx,
		`INSERT INTO wallets (user_id, balance) VALUES ($1, $2) RETURNING id`, userID, balance,
	).Scan(&walletID))
	return walletID
}

func balanceOf(t *testing.T, pool *pgxpool.Pool, walletID int64) int64 {
	t.Helper()
	var b int64
	require.NoError(t, pool.QueryRow(context.Background(),
		`SELECT balance FROM wallets WHERE id = $1`, walletID).Scan(&b))
	return b
}

// Saldo 1.000, ada 20 transfer @100 yang dikirim BERSAMAAN.
// Hasil yang benar: tepat 10 berhasil, 10 ditolak, saldo akhir 0 (tidak pernah minus).
func TestTransfer_Concurrent_NoOverdraft(t *testing.T) {
	pool := setupDB(t)
	repo := NewPostgresRepository(pool)
	from := createTestWallet(t, pool, 1000)
	to := createTestWallet(t, pool, 0)

	var success, insufficient atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			_, err := repo.Transfer(context.Background(), from, to, 100, "test konkuren")
			switch {
			case err == nil:
				success.Add(1)
			case errors.Is(err, ErrInsufficientBalance):
				insufficient.Add(1)
			default:
				t.Errorf("error tidak terduga: %v", err)
			}
		})
	}
	wg.Wait()

	assert.Equal(t, int32(10), success.Load())
	assert.Equal(t, int32(10), insufficient.Load())
	assert.Equal(t, int64(0), balanceOf(t, pool, from))
	assert.Equal(t, int64(1000), balanceOf(t, pool, to))
}

// Transfer A->B dan B->A bersamaan. Tanpa urutan penguncian yang konsisten,
// test ini akan gagal dengan error "deadlock detected" dari Postgres.
func TestTransfer_Concurrent_BothDirections_NoDeadlock(t *testing.T) {
	pool := setupDB(t)
	repo := NewPostgresRepository(pool)
	a := createTestWallet(t, pool, 1000)
	b := createTestWallet(t, pool, 1000)

	var wg sync.WaitGroup
	for i := range 50 {
		from, to := a, b
		if i%2 == 0 {
			from, to = b, a
		}
		wg.Go(func() {
			if _, err := repo.Transfer(context.Background(), from, to, 10, "bolak-balik"); err != nil {
				t.Errorf("transfer gagal: %v", err)
			}
		})
	}
	wg.Wait()

	// Uang tidak boleh hilang atau muncul dari udara: total tetap 2.000.
	assert.Equal(t, int64(2000), balanceOf(t, pool, a)+balanceOf(t, pool, b))
}
