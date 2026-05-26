package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/app"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/benchmark"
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
	if len(os.Args) > 1 && os.Args[1] == "--benchmark" {
		runBenchmark()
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

func runBenchmark() {
	flags := flag.NewFlagSet("benchmark", flag.ExitOnError)
	url := flags.String("url", "http://127.0.0.1:9000/nasa", "benchmark target URL")
	repeat := flags.Int("repeat", 200, "number of requests")
	concurrency := flags.Int("concurrency", 20, "number of concurrent workers")
	timeout := flags.Duration("timeout", 8*time.Second, "request timeout")
	if err := flags.Parse(os.Args[2:]); err != nil {
		os.Exit(1)
	}
	result, err := benchmark.Run(context.Background(), *url, *repeat, *concurrency, *timeout)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	if err := benchmark.WriteJSON(result); err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
