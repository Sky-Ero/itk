package wallet

import "github.com/google/uuid"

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
