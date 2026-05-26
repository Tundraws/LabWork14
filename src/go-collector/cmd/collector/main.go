package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/app"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/config"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--healthcheck" {
		client := http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get("http://localhost:8080/healthz")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		_ = resp.Body.Close()
		return
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(os.Environ())
	if err != nil {
		logger.Error("configuration error", "error", err)
		os.Exit(1)
	}
	if err := app.Run(ctx, cfg, logger); err != nil {
		logger.Error("collector stopped with error", "error", err)
		os.Exit(1)
	}
}
