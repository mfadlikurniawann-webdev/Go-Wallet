package wallet

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"wallet-api/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(r gin.IRouter) {
	r.GET("/wallet", h.getWallet)
	r.POST("/wallet/topup", h.topUp)
	r.POST("/wallet/transfer", h.transfer)
	r.GET("/wallet/transactions", h.history)
}

type topUpRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0"`
}

type transferRequest struct {
	ToEmail string `json:"to_email" binding:"required,email"`
	Amount  int64  `json:"amount" binding:"required,gt=0"`
	Note    string `json:"note" binding:"max=200"`
}

func (h *Handler) getWallet(c *gin.Context) {
	w, err := h.service.GetWallet(c.Request.Context(), auth.UserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *Handler) topUp(c *gin.Context) {
	var req topUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	w, err := h.service.TopUp(c.Request.Context(), auth.UserID(c), req.Amount)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *Handler) transfer(c *gin.Context) {
	var req transferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	w, err := h.service.Transfer(c.Request.Context(), auth.UserID(c), req.ToEmail, req.Amount, req.Note)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, w)
}

func (h *Handler) history(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit harus angka 1 sampai 100"})
		return
	}

	entries, err := h.service.History(c.Request.Context(), auth.UserID(c), limit)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": entries})
}

// writeError menerjemahkan error dari Service menjadi HTTP status code.
// Error yang tidak dikenal dianggap 500, detailnya hanya ditulis ke log
// (jangan bocorkan detail internal ke client).
func writeError(c *gin.Context, err error) {
	var rejected *RiskRejectedError
	switch {
	case errors.Is(err, ErrInvalidAmount), errors.Is(err, ErrSameWallet):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, ErrWalletNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrInsufficientBalance), errors.As(err, &rejected):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, ErrRiskUnavailable):
		log.Printf("risk-service error: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": ErrRiskUnavailable.Error()})
	default:
		log.Printf("error tidak terduga: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "terjadi kesalahan di server"})
	}
}
