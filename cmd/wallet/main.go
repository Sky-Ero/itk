package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"wallet/internal/app/walletapp"
	"wallet/internal/platform/config"
	"wallet/internal/wallet"
)

func main() {
	cfg, err := config.Load[wallet.Config]("")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		stop()
	}()

	if err := walletapp.New(&cfg).Run(ctx); err != nil {
		logger.Error("application error", slog.Any("error", err))
		os.Exit(1)
	}
}
