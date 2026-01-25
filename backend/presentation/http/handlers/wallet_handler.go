package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/kakebarai/wallet-backend/domain/wallet"
)

type WalletHandler struct {
	walletRepo wallet.Repository
}

func NewWalletHandler(walletRepo wallet.Repository) *WalletHandler {
	return &WalletHandler{
		walletRepo: walletRepo,
	}
}

type CreateWalletRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
	Currency   string `json:"currency" binding:"required"`
}

type WalletResponse struct {
	ID               string `json:"id"`
	CustomerID       string `json:"customer_id"`
	AvailableBalance int64  `json:"available_balance"`
	HeldBalance      int64  `json:"held_balance"`
	Currency         string `json:"currency"`
	Status           string `json:"status"`
}

func (h *WalletHandler) CreateWallet(c *gin.Context) {
	var req CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existingWallet, _ := h.walletRepo.GetByCustomerID(c.Request.Context(), req.CustomerID)
	if existingWallet != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "wallet already exists for customer"})
		return
	}

	w := wallet.NewWallet(req.CustomerID, common.Currency(req.Currency))

	err := h.walletRepo.Create(c.Request.Context(), w)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create wallet"})
		return
	}

	c.JSON(http.StatusCreated, WalletResponse{
		ID:               w.ID,
		CustomerID:       w.CustomerID,
		AvailableBalance: w.AvailableBalance.Int64(),
		HeldBalance:      w.HeldBalance.Int64(),
		Currency:         string(w.AvailableBalance.Currency),
		Status:           string(w.Status),
	})
}

func (h *WalletHandler) GetWallet(c *gin.Context) {
	walletID := c.Param("id")

	w, err := h.walletRepo.GetByID(c.Request.Context(), walletID)
	if err != nil {
		if err == wallet.ErrWalletNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "wallet not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get wallet"})
		return
	}

	c.JSON(http.StatusOK, WalletResponse{
		ID:               w.ID,
		CustomerID:       w.CustomerID,
		AvailableBalance: w.AvailableBalance.Int64(),
		HeldBalance:      w.HeldBalance.Int64(),
		Currency:         string(w.AvailableBalance.Currency),
		Status:           string(w.Status),
	})
}

func (h *WalletHandler) GetWalletBalance(c *gin.Context) {
	walletID := c.Param("id")

	w, err := h.walletRepo.GetByID(c.Request.Context(), walletID)
	if err != nil {
		if err == wallet.ErrWalletNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "wallet not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get wallet"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"wallet_id":         w.ID,
		"available_balance": w.AvailableBalance.Int64(),
		"held_balance":      w.HeldBalance.Int64(),
		"total_balance":     w.GetTotalBalance().Int64(),
		"currency":          string(w.AvailableBalance.Currency),
	})
}