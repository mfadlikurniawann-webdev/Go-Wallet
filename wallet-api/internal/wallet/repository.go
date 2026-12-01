package wallet

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetByUserID(ctx context.Context, userID int64) (Wallet, error)
	GetByEmail(ctx context.Context, email string) (Wallet, error)
	TopUp(ctx context.Context, walletID, amount int64) (Wallet, error)
	Transfer(ctx context.Context, fromWalletID, toWalletID, amount int64, note string) (Wallet, error)
	ListEntries(ctx context.Context, walletID int64, limit int) ([]LedgerEntry, error)
	TotalTransferOutToday(ctx context.Context, walletID int64) (int64, error)
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetByUserID(ctx context.Context, userID int64) (Wallet, error) {
	var w Wallet
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, balance, updated_at FROM wallets WHERE user_id = $1`,
		userID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	return w, err
}

func (r *PostgresRepository) GetByEmail(ctx context.Context, email string) (Wallet, error) {
	var w Wallet
	err := r.db.QueryRow(ctx,
		`SELECT w.id, w.user_id, w.balance, w.updated_at
		 FROM wallets w JOIN users u ON u.id = w.user_id
		 WHERE u.email = $1`,
		email,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	return w, err
}

// TopUp menambah saldo dan mencatatnya di ledger dalam SATU transaction.
// Tanpa transaction, bisa terjadi saldo bertambah tapi catatan ledger hilang
// (misal server mati di tengah jalan).
func (r *PostgresRepository) TopUp(ctx context.Context, walletID, amount int64) (Wallet, error) {
	tx, err := r.db.Begin(ctx) // BEGIN
	if err != nil {
		return Wallet{}, err
	}
	defer tx.Rollback(ctx) // ROLLBACK kalau belum Commit

	// "balance = balance + $1" dihitung di database (atomik),
	// BUKAN "baca saldo di Go, tambah, lalu tulis balik" yang rawan race condition.
	var w Wallet
	err = tx.QueryRow(ctx,
		`UPDATE wallets SET balance = balance + $1, updated_at = now()
		 WHERE id = $2
		 RETURNING id, user_id, balance, updated_at`,
		amount, walletID,
	).Scan(&w.ID, &w.UserID, &w.Balance, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	if err != nil {
		return Wallet{}, err
	}

	if err := insertEntry(ctx, tx, walletID, EntryTopUp, amount, w.Balance, nil, "Top up"); err != nil {
		return Wallet{}, err
	}

	return w, tx.Commit(ctx) // COMMIT
}

// Transfer memindahkan saldo antar wallet. Ini bagian paling penting di proyek ini.
//
// Masalah yang dicegah:
//  1. Race condition: dua transfer bersamaan dari wallet yang sama sama-sama
//     melihat saldo cukup, lalu saldo jadi minus. Dicegah dengan SELECT ... FOR UPDATE
//     (baris dikunci; transaksi lain harus menunggu sampai kita COMMIT/ROLLBACK).
//  2. Deadlock: transfer A->B dan B->A bersamaan, masing-masing memegang satu kunci
//     dan menunggu kunci lainnya. Dicegah dengan SELALU mengunci ID yang lebih kecil dulu.
//  3. Data setengah jadi: saldo pengirim berkurang tapi penerima tidak bertambah.
//     Dicegah karena semua langkah ada di dalam satu transaction.
func (r *PostgresRepository) Transfer(ctx context.Context, fromWalletID, toWalletID, amount int64, note string) (Wallet, error) {
	tx, err := r.db.Begin(ctx) // BEGIN
	if err != nil {
		return Wallet{}, err
	}
	defer tx.Rollback(ctx)

	// Langkah 1: kunci kedua wallet, urut dari ID terkecil.
	firstID, secondID := fromWalletID, toWalletID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}
	balances := map[int64]int64{}
	for _, id := range []int64{firstID, secondID} {
		var balance int64
		err := tx.QueryRow(ctx, `SELECT balance FROM wallets WHERE id = $1 FOR UPDATE`, id).Scan(&balance)
		if errors.Is(err, pgx.ErrNoRows) {
			return Wallet{}, ErrWalletNotFound
		}
		if err != nil {
			return Wallet{}, err
		}
		balances[id] = balance
	}

	// Langkah 2: cek saldo. Aman karena baris sudah terkunci,
	// tidak ada transaksi lain yang bisa mengubah saldo ini sekarang.
	if balances[fromWalletID] < amount {
		return Wallet{}, ErrInsufficientBalance // defer Rollback akan membatalkan transaction
	}

	// Langkah 3: pindahkan saldo.
	var sender Wallet
	err = tx.QueryRow(ctx,
		`UPDATE wallets SET balance = balance - $1, updated_at = now()
		 WHERE id = $2
		 RETURNING id, user_id, balance, updated_at`,
		amount, fromWalletID,
	).Scan(&sender.ID, &sender.UserID, &sender.Balance, &sender.UpdatedAt)
	if err != nil {
		return Wallet{}, err
	}

	var receiverBalance int64
	err = tx.QueryRow(ctx,
		`UPDATE wallets SET balance = balance + $1, updated_at = now()
		 WHERE id = $2
		 RETURNING balance`,
		amount, toWalletID,
	).Scan(&receiverBalance)
	if err != nil {
		return Wallet{}, err
	}

	// Langkah 4: catat di ledger untuk kedua pihak.
	if err := insertEntry(ctx, tx, fromWalletID, EntryTransferOut, amount, sender.Balance, &toWalletID, note); err != nil {
		return Wallet{}, err
	}
	if err := insertEntry(ctx, tx, toWalletID, EntryTransferIn, amount, receiverBalance, &fromWalletID, note); err != nil {
		return Wallet{}, err
	}

	// Langkah 5: COMMIT. Baru di titik ini semua perubahan "resmi" dan kunci dilepas.
	return sender, tx.Commit(ctx)
}

func (r *PostgresRepository) ListEntries(ctx context.Context, walletID int64, limit int) ([]LedgerEntry, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, type, amount, balance_after, counterparty_wallet_id, note, created_at
		 FROM ledger_entries
		 WHERE wallet_id = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2`,
		walletID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []LedgerEntry{} // bukan nil, supaya JSON-nya [] bukan null
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.Type, &e.Amount, &e.BalanceAfter, &e.CounterpartyWalletID, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (r *PostgresRepository) TotalTransferOutToday(ctx context.Context, walletID int64) (int64, error) {
	var total int64
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount), 0)
		 FROM ledger_entries
		 WHERE wallet_id = $1 AND type = 'TRANSFER_OUT' AND created_at >= date_trunc('day', now())`,
		walletID,
	).Scan(&total)
	return total, err
}

func insertEntry(ctx context.Context, tx pgx.Tx, walletID int64, typ EntryType, amount, balanceAfter int64, counterparty *int64, note string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO ledger_entries (wallet_id, type, amount, balance_after, counterparty_wallet_id, note)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		walletID, typ, amount, balanceAfter, counterparty, note,
	)
	return err
}
