package walletapp

import (
	"context"
	"fmt"

	"wallet/internal/platform/health"
	"wallet/internal/platform/httpx"
	"wallet/internal/platform/logger"
	"wallet/internal/platform/metrics"
	"wallet/internal/platform/repository/postgres"
	"wallet/internal/platform/run"
	"wallet/internal/wallet"

	"github.com/go-chi/chi/v5"
)

type App struct {
	cfg *wallet.Config
}

func New(cfg *wallet.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run(ctx context.Context) error {
	log := logger.NewLogger(a.cfg.Log)

	db, err := postgres.New(&a.cfg.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to Postgres: %w", err)
	}
	defer db.Close()
	metrics.RegisterDBPool("wallet", db.Pool())

	repo := wallet.NewRepository(db.Pool())
	service := wallet.NewService(repo, a.cfg.ShardsCount, a.cfg.BufferPerShard)
	service.Start(ctx)

	handler := wallet.NewHandler(service, repo)

	readyHandler := httpx.New(map[string]health.Pinger{
		"postgres": db,
	})

	r := chi.NewRouter()
	r.Use(metrics.HTTPMiddleware("wallet"))
	r.Use(httpx.Logging(log))

	r.Get("/healthz", readyHandler.Healthz)
	r.Get("/readyz", readyHandler.Readyz)
	r.Handle("/metrics", metrics.Handler())

	r.Post("/api/v1/wallet", handler.ProcessOperation)
	r.Get("/api/v1/wallets/{walletId}", handler.GetBalance)

	var g run.Group
	g.Add("http", func(ctx context.Context) error {
		return httpx.Serve(ctx, log, a.cfg.HTTP, r)
	})

	log.Info("starting wallet service")
	return g.Run(ctx)
}
