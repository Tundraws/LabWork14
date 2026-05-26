package coordination

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type Coordinator interface {
	AssignedShards(ctx context.Context, workerID string, shardCount int) ([]int, error)
	Close() error
}

type MemoryCoordinator struct{}

func (MemoryCoordinator) AssignedShards(_ context.Context, _ string, shardCount int) ([]int, error) {
	shards := make([]int, 0, shardCount)
	for i := 0; i < shardCount; i++ {
		shards = append(shards, i)
	}
	return shards, nil
}

func (MemoryCoordinator) Close() error { return nil }

type EtcdCoordinator struct {
	client *clientv3.Client
	ttl    int64
}

func NewEtcdCoordinator(endpoints []string) (*EtcdCoordinator, error) {
	client, err := clientv3.New(clientv3.Config{Endpoints: endpoints, DialTimeout: 2 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("connect etcd: %w", err)
	}
	return &EtcdCoordinator{client: client, ttl: 20}, nil
}

func NewWithFallback(endpoints []string, logger *slog.Logger) Coordinator {
	coordinator, err := NewEtcdCoordinator(endpoints)
	if err != nil {
		logger.Warn("etcd unavailable, using memory coordinator", "error", err)
		return MemoryCoordinator{}
	}
	return coordinator
}

func (c *EtcdCoordinator) AssignedShards(ctx context.Context, workerID string, shardCount int) ([]int, error) {
	lease, err := c.client.Grant(ctx, c.ttl)
	if err != nil {
		return nil, fmt.Errorf("grant etcd lease: %w", err)
	}
	key := "/climate-pipeline/workers/" + workerID
	if _, err := c.client.Put(ctx, key, time.Now().UTC().Format(time.RFC3339), clientv3.WithLease(lease.ID)); err != nil {
		return nil, fmt.Errorf("register worker: %w", err)
	}
	keepAlive, err := c.client.KeepAlive(ctx, lease.ID)
	if err != nil {
		return nil, fmt.Errorf("keep alive worker: %w", err)
	}
	go func() {
		for range keepAlive {
		}
	}()
	resp, err := c.client.Get(ctx, "/climate-pipeline/workers/", clientv3.WithPrefix())
	if err != nil {
		return nil, fmt.Errorf("list workers: %w", err)
	}
	workers := make([]string, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		parts := strings.Split(string(kv.Key), "/")
		workers = append(workers, parts[len(parts)-1])
	}
	sort.Strings(workers)
	index := 0
	for i, id := range workers {
		if id == workerID {
			index = i
			break
		}
	}
	shards := make([]int, 0, shardCount)
	for shard := 0; shard < shardCount; shard++ {
		if strconv.Itoa(shard%max(1, len(workers))) == strconv.Itoa(index) {
			shards = append(shards, shard)
		}
	}
	return shards, nil
}

func (c *EtcdCoordinator) Close() error {
	return c.client.Close()
}
