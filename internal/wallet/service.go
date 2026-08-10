package wallet

import (
	"context"
	"fmt"
	"wallet/internal/platform/shardedpool"

	"github.com/google/uuid"
)

type OperationJob struct {
	WalletID uuid.UUID
	OpType   OperationType
	Amount   int64
}

type Service struct {
	repo *Repository
	pool *shardedpool.Pool[OperationJob, int64]
}

func NewService(repo *Repository, shardsCount, bufferPerShard int) *Service {
	s := &Service{
		repo: repo,
	}

	s.pool = shardedpool.New(s.handleOperation, shardsCount, bufferPerShard)
	return s
}

func (s *Service) Start(ctx context.Context) {
	s.pool.Start(ctx)
}

func (s *Service) ProcessOperation(ctx context.Context, walletID uuid.UUID, opType OperationType, amount int64) (int64, error) {
	job := OperationJob{
		WalletID: walletID,
		OpType:   opType,
		Amount:   amount,
	}

	return s.pool.Submit(ctx, walletID.String(), job)
}

func (s *Service) handleOperation(ctx context.Context, job OperationJob) (int64, error) {
	switch job.OpType {
	case OpDeposit:
		return s.repo.Deposit(ctx, job.WalletID, job.Amount)
	case OpWithdraw:
		return s.repo.Withdraw(ctx, job.WalletID, job.Amount)
	default:
		return 0, fmt.Errorf("%w: %s", ErrInvalidOperation, job.OpType)
	}
}
