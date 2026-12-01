// Package wallet menangani saldo: lihat saldo, top-up, transfer, dan riwayat mutasi.
package wallet

import (
	"errors"
	"time"
)

type Wallet struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Balance   int64     `json:"balance"` // dalam rupiah, selalu bilangan bulat
	UpdatedAt time.Time `json:"updated_at"`
}

type EntryType string

const (
	EntryTopUp       EntryType = "TOPUP"
	EntryTransferIn  EntryType = "TRANSFER_IN"
	EntryTransferOut EntryType = "TRANSFER_OUT"
)

// LedgerEntry adalah satu baris riwayat mutasi saldo.
type LedgerEntry struct {
	ID                   int64     `json:"id"`
	Type                 EntryType `json:"type"`
	Amount               int64     `json:"amount"`
	BalanceAfter         int64     `json:"balance_after"`
	CounterpartyWalletID *int64    `json:"counterparty_wallet_id,omitempty"` // pointer karena bisa NULL
	Note                 string    `json:"note"`
	CreatedAt            time.Time `json:"created_at"`
}

var (
	ErrWalletNotFound      = errors.New("wallet tidak ditemukan")
	ErrInsufficientBalance = errors.New("saldo tidak cukup")
	ErrInvalidAmount       = errors.New("nominal harus lebih dari 0")
	ErrSameWallet          = errors.New("tidak bisa transfer ke wallet sendiri")
	ErrRiskUnavailable     = errors.New("layanan pengecekan risiko sedang tidak tersedia")
)

// RiskRejectedError dipakai saat risk-service menolak transfer.
// Dibuat sebagai tipe (bukan sekadar errors.New) supaya bisa membawa alasan penolakan.
type RiskRejectedError struct {
	Reason string
}

func (e *RiskRejectedError) Error() string {
	return "transfer ditolak: " + e.Reason
}
