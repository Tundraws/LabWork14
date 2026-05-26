package pipeline

import (
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
)

type WindowAggregator struct {
	collectorID string
	size        time.Duration
	windows     map[int]*windowState
}

type windowState struct {
	start      time.Time
	end        time.Time
	count      int
	sumTemp    float64
	minTemp    float64
	maxTemp    float64
	sumCloud   float64
	source     string
	firstEvent time.Time
}

func NewWindowAggregator(collectorID string, size time.Duration) *WindowAggregator {
	return &WindowAggregator{collectorID: collectorID, size: size, windows: map[int]*windowState{}}
}

func (a *WindowAggregator) Add(item climate.Observation) []climate.WindowAggregate {
	windowStart := item.CollectedAt.Truncate(a.size)
	state := a.windows[item.ShardID]
	if state == nil {
		a.windows[item.ShardID] = newWindowState(item, windowStart, a.size)
		return nil
	}
	if !state.start.Equal(windowStart) {
		closed := a.close(item.ShardID, item.CollectedAt)
		a.windows[item.ShardID] = newWindowState(item, windowStart, a.size)
		return []climate.WindowAggregate{closed}
	}
	state.count++
	state.sumTemp += item.Temperature
	state.sumCloud += item.CloudScore
	if item.Temperature < state.minTemp {
		state.minTemp = item.Temperature
	}
	if item.Temperature > state.maxTemp {
		state.maxTemp = item.Temperature
	}
	return nil
}

func (a *WindowAggregator) Flush(now time.Time) []climate.WindowAggregate {
	result := make([]climate.WindowAggregate, 0, len(a.windows))
	for shardID := range a.windows {
		result = append(result, a.close(shardID, now))
		delete(a.windows, shardID)
	}
	return result
}

func (a *WindowAggregator) close(shardID int, now time.Time) climate.WindowAggregate {
	state := a.windows[shardID]
	if state.count == 0 {
		return climate.WindowAggregate{
			ShardID:     shardID,
			WindowStart: state.start,
			WindowEnd:   state.end,
			CollectorID: a.collectorID,
		}
	}
	return climate.WindowAggregate{
		ShardID:        shardID,
		WindowStart:    state.start,
		WindowEnd:      state.end,
		Count:          state.count,
		AverageTemp:    state.sumTemp / float64(state.count),
		MinTemp:        state.minTemp,
		MaxTemp:        state.maxTemp,
		AverageCloud:   state.sumCloud / float64(state.count),
		Source:         state.source,
		CollectorID:    a.collectorID,
		ProcessingTime: now.Sub(state.firstEvent).Milliseconds(),
	}
}

func newWindowState(item climate.Observation, start time.Time, size time.Duration) *windowState {
	return &windowState{
		start:      start,
		end:        start.Add(size),
		count:      1,
		sumTemp:    item.Temperature,
		minTemp:    item.Temperature,
		maxTemp:    item.Temperature,
		sumCloud:   item.CloudScore,
		source:     item.Source,
		firstEvent: item.CollectedAt,
	}
}
