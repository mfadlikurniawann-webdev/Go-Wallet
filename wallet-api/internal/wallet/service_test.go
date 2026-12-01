package wallet

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"wallet-api/internal/risk"
)

// Unit test di file ini TIDAK butuh database maupun risk-service.
// Keduanya diganti mock, jadi yang dites murni aturan bisnis di Service.

// --- Mock Repository ---

type mockRepo struct{ mock.Mock }

func (m *mockRepo) GetByUserID(ctx context.Context, userID int64) (Wallet, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(Wallet), args.Error(1)
}

func (m *mockRepo) GetByEmail(ctx context.Context, email string) (Wallet, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(Wallet), args.Error(1)
}

func (m *mockRepo) TopUp(ctx context.Context, walletID, amount int64) (Wallet, error) {
	args := m.Called(ctx, walletID, amount)
	return args.Get(0).(Wallet), args.Error(1)
}

func (m *mockRepo) Transfer(ctx context.Context, from, to, amount int64, note string) (Wallet, error) {
	args := m.Called(ctx, from, to, amount, note)
	return args.Get(0).(Wallet), args.Error(1)
}

func (m *mockRepo) ListEntries(ctx context.Context, walletID int64, limit int) ([]LedgerEntry, error) {
	args := m.Called(ctx, walletID, limit)
	return args.Get(0).([]LedgerEntry), args.Error(1)
}

func (m *mockRepo) TotalTransferOutToday(ctx context.Context, walletID int64) (int64, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(int64), args.Error(1)
}

// --- Mock risk.Checker ---

type mockRisk struct{ mock.Mock }

func (m *mockRisk) Check(ctx context.Context, req risk.CheckRequest) (risk.CheckResult, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(risk.CheckResult), args.Error(1)
}

// --- Test TopUp ---

func TestTopUp_InvalidAmount(t *testing.T) {
	// Table-driven test: satu fungsi test untuk banyak kasus.
	for _, amount := range []int64{0, -1, -50000} {
		repo := new(mockRepo)
		svc := NewService(repo, new(mockRisk))

		_, err := svc.TopUp(context.Background(), 1, amount)

		assert.ErrorIs(t, err, ErrInvalidAmount, "amount=%d", amount)
		repo.AssertNotCalled(t, "TopUp", mock.Anything, mock.Anything, mock.Anything)
	}
}

func TestTopUp_Success(t *testing.T) {
	repo := new(mockRepo)
	repo.On("GetByUserID", mock.Anything, int64(1)).Return(Wallet{ID: 10, UserID: 1}, nil)
	repo.On("TopUp", mock.Anything, int64(10), int64(50000)).Return(Wallet{ID: 10, Balance: 50000}, nil)

	w, err := NewService(repo, new(mockRisk)).TopUp(context.Background(), 1, 50000)

	require.NoError(t, err)
	assert.Equal(t, int64(50000), w.Balance)
	repo.AssertExpectations(t)
}

// --- Test Transfer ---

// setupTransfer menyiapkan skenario umum: user 1 (wallet 10) transfer ke budi (wallet 20).
func setupTransfer() (*mockRepo, *mockRisk, *Service) {
	repo := new(mockRepo)
	checker := new(mockRisk)
	repo.On("GetByUserID", mock.Anything, int64(1)).Return(Wallet{ID: 10, UserID: 1, Balance: 100000}, nil)
	repo.On("GetByEmail", mock.Anything, "budi@example.com").Return(Wallet{ID: 20, UserID: 2}, nil)
	repo.On("TotalTransferOutToday", mock.Anything, int64(10)).Return(int64(0), nil)
	return repo, checker, NewService(repo, checker)
}

func TestTransfer_Success(t *testing.T) {
	repo, checker, svc := setupTransfer()
	checker.On("Check", mock.Anything, risk.CheckRequest{UserID: 1, Amount: 25000, TodayTotal: 0}).
		Return(risk.CheckResult{Allowed: true}, nil)
	repo.On("Transfer", mock.Anything, int64(10), int64(20), int64(25000), "bayar makan").
		Return(Wallet{ID: 10, Balance: 75000}, nil)

	w, err := svc.Transfer(context.Background(), 1, " Budi@Example.com ", 25000, "bayar makan")

	require.NoError(t, err)
	assert.Equal(t, int64(75000), w.Balance)
	repo.AssertExpectations(t)
	checker.AssertExpectations(t)
}

func TestTransfer_ToSelf(t *testing.T) {
	repo := new(mockRepo)
	repo.On("GetByUserID", mock.Anything, int64(1)).Return(Wallet{ID: 10, UserID: 1}, nil)
	repo.On("GetByEmail", mock.Anything, "saya@example.com").Return(Wallet{ID: 10, UserID: 1}, nil)

	_, err := NewService(repo, new(mockRisk)).Transfer(context.Background(), 1, "saya@example.com", 1000, "")

	assert.ErrorIs(t, err, ErrSameWallet)
}

func TestTransfer_RejectedByRisk(t *testing.T) {
	repo, checker, svc := setupTransfer()
	checker.On("Check", mock.Anything, mock.Anything).
		Return(risk.CheckResult{Allowed: false, Reason: "melebihi batas per transaksi"}, nil)

	_, err := svc.Transfer(context.Background(), 1, "budi@example.com", 9_000_000, "")

	var rejected *RiskRejectedError
	require.ErrorAs(t, err, &rejected)
	assert.Equal(t, "melebihi batas per transaksi", rejected.Reason)
	// Yang paling penting: saldo TIDAK BOLEH berpindah.
	repo.AssertNotCalled(t, "Transfer", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestTransfer_RiskServiceDown_FailClosed(t *testing.T) {
	repo, checker, svc := setupTransfer()
	checker.On("Check", mock.Anything, mock.Anything).
		Return(risk.CheckResult{}, errors.New("connection refused"))

	_, err := svc.Transfer(context.Background(), 1, "budi@example.com", 1000, "")

	assert.ErrorIs(t, err, ErrRiskUnavailable)
	repo.AssertNotCalled(t, "Transfer", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
