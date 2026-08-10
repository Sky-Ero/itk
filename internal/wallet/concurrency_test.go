//go:build integration

package wallet_test

import (
	"context"
	"sync"
	"testing"

	"wallet/internal/platform/testsupport"
	"wallet/internal/wallet"
	"wallet/migrations"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHighConcurrency1000RPS(t *testing.T) {
	dbPool := testsupport.StartPostgres(t, migrations.WalletFS)
	repo := wallet.NewRepository(dbPool)
	service := wallet.NewService(repo, 64, 2000)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	service.Start(ctx)

	walletID := uuid.New()

	_, err := service.ProcessOperation(ctx, walletID, wallet.OpDeposit, 100000)
	require.NoError(t, err)

	var wg sync.WaitGroup
	concurrentRequests := 1000
	errChan := make(chan error, concurrentRequests)

	for i := 0; i < concurrentRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := service.ProcessOperation(ctx, walletID, wallet.OpWithdraw, 10)
			if err != nil {
				errChan <- err
			}
		}()
	}

	wg.Wait()
	close(errChan)

	for err := range errChan {
		assert.NoError(t, err, "Data race on wallet")
	}

	w, err := repo.GetByID(ctx, walletID)
	require.NoError(t, err)
	assert.Equal(t, int64(90000), w.Balance)
}
