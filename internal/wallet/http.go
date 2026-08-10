package wallet

import (
	"encoding/json"
	"errors"
	"net/http"
	"wallet/internal/platform/shardedpool"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// WalletRequest supports both walletId and valletId just in case
type WalletRequest struct {
	WalletID      *uuid.UUID    `json:"walletId,omitempty"`
	ValletID      *uuid.UUID    `json:"valletId,omitempty"`
	OperationType OperationType `json:"operationType"`
	Amount        int64         `json:"amount"`
}

func (r *WalletRequest) GetID() uuid.UUID {
	if r.WalletID != nil {
		return *r.WalletID
	}
	if r.ValletID != nil {
		return *r.ValletID
	}
	return uuid.Nil
}

type Handler struct {
	service *Service
	repo    *Repository
}

func NewHandler(service *Service, repo *Repository) *Handler {
	return &Handler{service: service, repo: repo}
}

func (h *Handler) ProcessOperation(w http.ResponseWriter, r *http.Request) {
	var req WalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	walletID := req.GetID()
	if walletID == uuid.Nil {
		h.writeError(w, http.StatusBadRequest, "walletId is required")
		return
	}

	if req.Amount <= 0 {
		h.writeError(w, http.StatusBadRequest, "amount must be greater than zero")
		return
	}

	if !req.OperationType.IsValid() {
		h.writeError(w, http.StatusBadRequest, "invalid operationType")
		return
	}

	newBalance, err := h.service.ProcessOperation(r.Context(), walletID, req.OperationType, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, ErrInsufficientFund):
			h.writeError(w, http.StatusBadRequest, "insufficient funds")
		case errors.Is(err, ErrWalletNotFound):
			h.writeError(w, http.StatusNotFound, "wallet not found")
		case errors.Is(err, shardedpool.ErrQueueFull):
			h.writeError(w, http.StatusServiceUnavailable, "service busy")
		default:
			h.writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"walletId": walletID,
		"amount":   newBalance,
	})
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "walletId")
	walletID, err := uuid.Parse(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid wallet UUID")
		return
	}

	wModel, err := h.repo.GetByID(r.Context(), walletID)
	if err != nil {
		if errors.Is(err, ErrWalletNotFound) {
			h.writeError(w, http.StatusNotFound, "wallet not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"walletId": wModel.ID,
		"amount":   wModel.Balance,
	})
}

func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
