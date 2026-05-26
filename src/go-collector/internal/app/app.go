package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/config"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/coordination"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/metrics"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/pipeline"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/transport"
	"github.com/Tundraws/LabWork14/src/go-collector/internal/validation"
)

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	registry := &metrics.Registry{}
	aggregateStore := pipeline.NewAggregateStore()
	healthServer := metrics.NewServer(cfg.HTTPAddress, registry, aggregateStore)
	go func() {
		if err := healthServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("health server failed", "error", err)
		}
	}()

	coordinator := coordination.NewWithFallback(cfg.ETCDEndpoints, logger)
	defer coordinator.Close()
	publisher := transport.NewWithFallback(cfg.NATSURL, cfg.NATSSubject, logger)
	defer publisher.Close()

	client := climate.NewNASAClient(cfg.NASABaseURL, &http.Client{Timeout: cfg.RequestTimeout})
	validator := validation.RangeValidator{}
	aggregator := pipeline.NewWindowAggregator(cfg.WorkerID, cfg.WindowSize)

	shards, err := coordinator.AssignedShards(ctx, cfg.WorkerID, cfg.ShardCount)
	if err != nil {
		logger.Warn("coordination failed, collecting all shards", "error", err)
		shards, _ = coordination.MemoryCoordinator{}.AssignedShards(ctx, cfg.WorkerID, cfg.ShardCount)
	}
	ticker := time.NewTicker(cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			for _, aggregate := range aggregator.Flush(time.Now().UTC()) {
				aggregateStore.Add(aggregate)
				_ = publisher.Publish(context.Background(), aggregate)
			}
			if cfg.EnableArrowFile {
				if err := transport.NewArrowWriter(cfg.ArrowOutputPath).Write(context.Background(), aggregateStore.Snapshot()); err != nil {
					return err
				}
			}
			return metrics.Shutdown(context.Background(), healthServer)
		case <-ticker.C:
			for _, shardID := range shards {
				item, err := client.Fetch(ctx, shardID)
				if err != nil {
					registry.Failures.Add(1)
					logger.Warn("fetch failed", "shard_id", shardID, "error", err)
					continue
				}
				if err := validator.Validate(item); err != nil {
					registry.Failures.Add(1)
					logger.Warn("validation failed", "shard_id", shardID, "error", err)
					continue
				}
				registry.Collected.Add(1)
				for _, aggregate := range aggregator.Add(item) {
					if err := publisher.Publish(ctx, aggregate); err != nil {
						registry.Failures.Add(1)
						logger.Warn("publish failed", "error", err)
						continue
					}
					registry.Published.Add(1)
					aggregateStore.Add(aggregate)
				}
			}
		}
	}
}
