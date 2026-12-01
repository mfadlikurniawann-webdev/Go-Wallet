package risk

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// httptest.NewServer membuat server HTTP palsu, jadi kita bisa mengetes
// klien tanpa menjalankan risk-service Rust yang asli.

func TestHTTPChecker_Allowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/check", r.URL.Path)

		var req CheckRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		assert.Equal(t, CheckRequest{UserID: 1, Amount: 5000, TodayTotal: 2000}, req)

		_ = json.NewEncoder(w).Encode(CheckResult{Allowed: true, Reason: "ok"})
	}))
	defer srv.Close()

	result, err := NewHTTPChecker(srv.URL).Check(context.Background(),
		CheckRequest{UserID: 1, Amount: 5000, TodayTotal: 2000})

	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestHTTPChecker_Rejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(CheckResult{Allowed: false, Reason: "melebihi batas harian"})
	}))
	defer srv.Close()

	result, err := NewHTTPChecker(srv.URL).Check(context.Background(), CheckRequest{Amount: 1})

	require.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Equal(t, "melebihi batas harian", result.Reason)
}

func TestHTTPChecker_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := NewHTTPChecker(srv.URL).Check(context.Background(), CheckRequest{Amount: 1})
	assert.Error(t, err)
}
