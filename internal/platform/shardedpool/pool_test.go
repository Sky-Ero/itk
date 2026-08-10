package shardedpool_test

import (
	"context"
	"sync"
	"testing"
	"wallet/internal/platform/shardedpool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShardedPool_SequentialExecution(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	executionHistory := make([]int, 0)

	handler := func(ctx context.Context, data int) (int, error) {
		mu.Lock()
		executionHistory = append(executionHistory, data)
		mu.Unlock()
		return data * 2, nil
	}

	pool := shardedpool.New(handler, 16, 100)
	pool.Start(ctx)

	var wg sync.WaitGroup
	for i := 1; i <= 50; i++ {
		wg.Add(1)
		val := i
		go func() {
			defer wg.Done()
			res, err := pool.Submit(ctx, "same-wallet-key", val)
			assert.NoError(t, err)
			assert.Equal(t, val*2, res)
		}()
	}

	wg.Wait()
	require.Len(t, executionHistory, 50)
}
