package pipeline

import (
	"testing"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
)

func TestWindowAggregatorFlushesTemperatureProperties(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	aggregator := NewWindowAggregator("collector-test", time.Minute)
	items := []climate.Observation{
		{ShardID: 1, Temperature: 10, CloudScore: 20, CollectedAt: base, Source: "fallback"},
		{ShardID: 1, Temperature: 20, CloudScore: 40, CollectedAt: base.Add(10 * time.Second), Source: "fallback"},
	}

	for _, item := range items {
		if closed := aggregator.Add(item); len(closed) != 0 {
			t.Fatalf("window should not close before boundary")
		}
	}
	closed := aggregator.Flush(base.Add(time.Minute))

	if len(closed) != 1 {
		t.Fatalf("expected one aggregate, got %d", len(closed))
	}
	got := closed[0]
	if got.Count != len(items) {
		t.Fatalf("expected count %d, got %d", len(items), got.Count)
	}
	if got.MinTemp > got.AverageTemp || got.AverageTemp > got.MaxTemp {
		t.Fatalf("average temperature must be between min and max: %+v", got)
	}
	if got.AverageCloud <= 0 {
		t.Fatalf("average cloud score must be positive")
	}
}

func TestWindowAggregatorClosesOnWindowBoundary(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	aggregator := NewWindowAggregator("collector-test", time.Minute)
	aggregator.Add(climate.Observation{
		ShardID:     2,
		Temperature: 5,
		CloudScore:  10,
		CollectedAt: base,
		Source:      "fallback",
	})

	closed := aggregator.Add(climate.Observation{
		ShardID:     2,
		Temperature: 7,
		CloudScore:  12,
		CollectedAt: base.Add(time.Minute),
		Source:      "fallback",
	})

	if len(closed) != 1 {
		t.Fatalf("expected previous window to close, got %d aggregates", len(closed))
	}
	if !closed[0].WindowStart.Equal(base) {
		t.Fatalf("unexpected first window start: %s", closed[0].WindowStart)
	}
}
