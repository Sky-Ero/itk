package wallet

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrWalletNotFound   = errors.New("wallet not found")
	ErrInsufficientFund = errors.New("insufficient funds")
	ErrInvalidAmount    = errors.New("amount must be greater than zero")
	ErrInvalidOperation = errors.New("invalid operation type")
	ErrQueueFull        = errors.New("service busy, try again")
)

type OperationType string

const (
	OpDeposit  OperationType = "DEPOSIT"
	OpWithdraw OperationType = "WITHDRAW"
)

func (o OperationType) IsValid() bool {
	return o == OpDeposit || o == OpWithdraw
}

type Wallet struct {
	ID        uuid.UUID `db:"id" json:"walletId"`
	Balance   int64     `db:"balance" json:"amount"`
	CreatedAt time.Time `db:"created_at" json:"-"`
	UpdatedAt time.Time `db:"updated_at" json:"-"`
}
