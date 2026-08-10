package shardedpool

import (
	"context"
	"errors"
	"hash/fnv"
	"sync"
)

var ErrQueueFull = errors.New("sharded pool queue is full")

type Handler[T any, R any] func(ctx context.Context, data T) (R, error)

type job[T any, R any] struct {
	ctx   context.Context
	data  T
	resCh chan result[R]
}

type result[R any] struct {
	val R
	err error
}

type Pool[T any, R any] struct {
	handler     Handler[T, R]
	shards      []chan job[T, R]
	shardsCount uint32
	wg          sync.WaitGroup
}

func New[T any, R any](handler Handler[T, R], shardsCount, bufferPerShard int) *Pool[T, R] {
	p := &Pool[T, R]{
		handler:     handler,
		shardsCount: uint32(shardsCount),
		shards:      make([]chan job[T, R], shardsCount),
	}

	for i := 0; i < shardsCount; i++ {
		p.shards[i] = make(chan job[T, R], bufferPerShard)
	}

	return p
}

func (p *Pool[T, R]) Start(ctx context.Context) {
	for i := 0; i < int(p.shardsCount); i++ {
		p.wg.Add(1)
		go p.worker(ctx, p.shards[i])
	}
}

func (p *Pool[T, R]) worker(ctx context.Context, ch chan job[T, R]) {
	defer p.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-ch:
			if !ok {
				return
			}
			p.processJob(j)
		}
	}
}

func (p *Pool[T, R]) processJob(j job[T, R]) {
	if j.ctx.Err() != nil {
		return
	}

	val, err := p.handler(j.ctx, j.data)

	select {
	case j.resCh <- result[R]{val: val, err: err}:
	case <-j.ctx.Done():
	}
}

func (p *Pool[T, R]) Submit(ctx context.Context, shardingKey string, data T) (R, error) {
	shardIdx := p.getShardIndex(shardingKey)
	resCh := make(chan result[R], 1)

	j := job[T, R]{
		ctx:   ctx,
		data:  data,
		resCh: resCh,
	}

	select {
	case p.shards[shardIdx] <- j:
	case <-ctx.Done():
		var zero R
		return zero, ctx.Err()
	default:
		var zero R
		return zero, ErrQueueFull
	}

	select {
	case res := <-resCh:
		return res.val, res.err
	case <-ctx.Done():
		var zero R
		return zero, ctx.Err()
	}
}

func (p *Pool[T, R]) getShardIndex(key string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return h.Sum32() % p.shardsCount
}
