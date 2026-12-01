package wallet

import (
	"context"
	"fmt"
	"strings"

	"wallet-api/internal/risk"
)

type Service struct {
	repo Repository
	risk risk.Checker
}

func NewService(repo Repository, checker risk.Checker) *Service {
	return &Service{repo: repo, risk: checker}
}

func (s *Service) GetWallet(ctx context.Context, userID int64) (Wallet, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *Service) TopUp(ctx context.Context, userID, amount int64) (Wallet, error) {
	if amount <= 0 {
		return Wallet{}, ErrInvalidAmount
	}
	w, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return Wallet{}, err
	}
	return s.repo.TopUp(ctx, w.ID, amount)
}

// Transfer: validasi -> tanya risk-service (Rust) -> eksekusi di database.
func (s *Service) Transfer(ctx context.Context, userID int64, toEmail string, amount int64, note string) (Wallet, error) {
	if amount <= 0 {
		return Wallet{}, ErrInvalidAmount
	}

	from, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return Wallet{}, err
	}
	to, err := s.repo.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(toEmail)))
	if err != nil {
		return Wallet{}, err
	}
	if from.ID == to.ID {
		return Wallet{}, ErrSameWallet
	}

	todayTotal, err := s.repo.TotalTransferOutToday(ctx, from.ID)
	if err != nil {
		return Wallet{}, err
	}

	result, err := s.risk.Check(ctx, risk.CheckRequest{
		UserID:     userID,
		Amount:     amount,
		TodayTotal: todayTotal,
	})
	if err != nil {
		// "Fail closed": kalau risk-service mati, transfer DITOLAK.
		// Untuk sistem keuangan, lebih aman menolak daripada meloloskan tanpa pengecekan.
		return Wallet{}, fmt.Errorf("%w: %v", ErrRiskUnavailable, err)
	}
	if !result.Allowed {
		return Wallet{}, &RiskRejectedError{Reason: result.Reason}
	}

	return s.repo.Transfer(ctx, from.ID, to.ID, amount, note)
}

func (s *Service) History(ctx context.Context, userID int64, limit int) ([]LedgerEntry, error) {
	w, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListEntries(ctx, w.ID, limit)
}
