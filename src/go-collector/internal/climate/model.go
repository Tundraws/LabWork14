package climate

import "time"

type Observation struct {
	ShardID     int       `json:"shard_id"`
	Source      string    `json:"source"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	Temperature float64   `json:"temperature"`
	CloudScore  float64   `json:"cloud_score"`
	ObservedAt  time.Time `json:"observed_at"`
	CollectedAt time.Time `json:"collected_at"`
	ProviderID  string    `json:"provider_id"`
}

type WindowAggregate struct {
	ShardID        int       `json:"shard_id"`
	WindowStart    time.Time `json:"window_start"`
	WindowEnd      time.Time `json:"window_end"`
	Count          int       `json:"count"`
	AverageTemp    float64   `json:"average_temperature"`
	MinTemp        float64   `json:"min_temperature"`
	MaxTemp        float64   `json:"max_temperature"`
	AverageCloud   float64   `json:"average_cloud_score"`
	Source         string    `json:"source"`
	CollectorID    string    `json:"collector_id"`
	ProcessingTime int64     `json:"processing_time_ms"`
}
