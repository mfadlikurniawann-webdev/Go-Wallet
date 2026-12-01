// Package database membuat connection pool ke PostgreSQL.
package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect membuat pool koneksi dan memastikan database bisa dihubungi.
// Pool = kumpulan koneksi yang dipakai ulang, jauh lebih efisien daripada
// membuka koneksi baru di setiap request.
func Connect(url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
