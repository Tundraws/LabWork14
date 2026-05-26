package pipeline

import (
	"sync"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
)

type AggregateStore struct {
	mu    sync.RWMutex
	items []climate.WindowAggregate
}

func NewAggregateStore() *AggregateStore {
	return &AggregateStore{items: []climate.WindowAggregate{}}
}

func (s *AggregateStore) Add(item climate.WindowAggregate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, item)
}

func (s *AggregateStore) AddMany(items []climate.WindowAggregate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, items...)
}

func (s *AggregateStore) Snapshot() []climate.WindowAggregate {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]climate.WindowAggregate, len(s.items))
	copy(result, s.items)
	return result
}
