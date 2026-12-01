// Package risk adalah klien untuk risk-service (ditulis dengan Rust).
// risk-service memutuskan apakah sebuah transfer boleh dilakukan
// (misalnya: melebihi batas per transaksi atau batas harian).
package risk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type CheckRequest struct {
	UserID     int64 `json:"user_id"`
	Amount     int64 `json:"amount"`
	TodayTotal int64 `json:"today_total"` // total transfer keluar hari ini (sebelum transaksi ini)
}

type CheckResult struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

// Checker adalah interface, sehingga di unit test kita bisa memakai mock
// tanpa harus menjalankan risk-service sungguhan.
type Checker interface {
	Check(ctx context.Context, req CheckRequest) (CheckResult, error)
}

// HTTPChecker memanggil risk-service lewat HTTP.
type HTTPChecker struct {
	baseURL string
	client  *http.Client
}

func NewHTTPChecker(baseURL string) *HTTPChecker {
	return &HTTPChecker{
		baseURL: baseURL,
		// Selalu pasang timeout. Tanpa timeout, request bisa menggantung selamanya.
		client: &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *HTTPChecker) Check(ctx context.Context, req CheckRequest) (CheckResult, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return CheckResult{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/check", bytes.NewReader(body))
	if err != nil {
		return CheckResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return CheckResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{}, fmt.Errorf("risk-service membalas status %d", resp.StatusCode)
	}

	var result CheckResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return CheckResult{}, err
	}
	return result, nil
}

// AllowAllChecker selalu mengizinkan. Dipakai saat RISK_SERVICE_URL kosong.
type AllowAllChecker struct{}

func (AllowAllChecker) Check(context.Context, CheckRequest) (CheckResult, error) {
	return CheckResult{Allowed: true, Reason: "risk check dimatikan"}, nil
}
