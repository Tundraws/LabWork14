package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	WorkerID        string
	HTTPAddress     string
	NASABaseURL     string
	ETCDEndpoints   []string
	NATSURL         string
	NATSSubject     string
	ShardCount      int
	WindowSize      time.Duration
	PollInterval    time.Duration
	RequestTimeout  time.Duration
	EnableArrowFile bool
	ArrowOutputPath string
}

func Load(environ []string) (Config, error) {
	values := map[string]string{}
	for _, item := range environ {
		key, value, ok := strings.Cut(item, "=")
		if ok {
			values[key] = value
		}
	}

	cfg := Config{
		WorkerID:        get(values, "WORKER_ID", "collector-1"),
		HTTPAddress:     get(values, "HTTP_ADDRESS", ":8080"),
		NASABaseURL:     get(values, "NASA_BASE_URL", "https://api.nasa.gov/planetary/earth/assets"),
		ETCDEndpoints:   split(get(values, "ETCD_ENDPOINTS", "localhost:2379")),
		NATSURL:         get(values, "NATS_URL", "nats://localhost:4222"),
		NATSSubject:     get(values, "NATS_SUBJECT", "climate.windows"),
		ShardCount:      getInt(values, "SHARD_COUNT", 4),
		WindowSize:      getDuration(values, "WINDOW_SIZE", 30*time.Second),
		PollInterval:    getDuration(values, "POLL_INTERVAL", 10*time.Second),
		RequestTimeout:  getDuration(values, "REQUEST_TIMEOUT", 8*time.Second),
		EnableArrowFile: getBool(values, "ENABLE_ARROW_FILE", true),
		ArrowOutputPath: get(values, "ARROW_OUTPUT_PATH", "data/climate_windows.arrow"),
	}
	if cfg.ShardCount < 1 {
		return Config{}, fmt.Errorf("SHARD_COUNT must be positive")
	}
	if cfg.WindowSize <= 0 || cfg.PollInterval <= 0 || cfg.RequestTimeout <= 0 {
		return Config{}, fmt.Errorf("durations must be positive")
	}
	return cfg, nil
}

func get(values map[string]string, key string, fallback string) string {
	if value, ok := values[key]; ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func split(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func getInt(values map[string]string, key string, fallback int) int {
	value, ok := values[key]
	if !ok {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getBool(values map[string]string, key string, fallback bool) bool {
	value, ok := values[key]
	if !ok {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getDuration(values map[string]string, key string, fallback time.Duration) time.Duration {
	value, ok := values[key]
	if !ok {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
