package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
	"github.com/nats-io/nats.go"
)

type Publisher interface {
	Publish(ctx context.Context, item climate.WindowAggregate) error
	Close() error
}

type MemoryPublisher struct {
	Items []climate.WindowAggregate
}

func (p *MemoryPublisher) Publish(_ context.Context, item climate.WindowAggregate) error {
	p.Items = append(p.Items, item)
	return nil
}

func (p *MemoryPublisher) Close() error { return nil }

type NATSPublisher struct {
	conn    *nats.Conn
	subject string
}

func NewNATSPublisher(url string, subject string) (*NATSPublisher, error) {
	conn, err := nats.Connect(url, nats.Timeout(2*time.Second), nats.Name("climate-go-collector"))
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}
	return &NATSPublisher{conn: conn, subject: subject}, nil
}

func NewWithFallback(url string, subject string, logger *slog.Logger) Publisher {
	publisher, err := NewNATSPublisher(url, subject)
	if err != nil {
		logger.Warn("nats unavailable, using memory publisher", "error", err)
		return &MemoryPublisher{}
	}
	return publisher
}

func (p *NATSPublisher) Publish(ctx context.Context, item climate.WindowAggregate) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("marshal aggregate: %w", err)
	}
	done := make(chan error, 1)
	go func() {
		done <- p.conn.Publish(p.subject, payload)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (p *NATSPublisher) Close() error {
	p.conn.Drain()
	p.conn.Close()
	return nil
}
