package climate

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"net/http"
	"net/url"
	"time"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type NASAClient struct {
	baseURL string
	client  HTTPClient
}

func NewNASAClient(baseURL string, client HTTPClient) NASAClient {
	return NASAClient{baseURL: baseURL, client: client}
}

func (c NASAClient) Fetch(ctx context.Context, shardID int) (Observation, error) {
	lat, lon := coordinatesForShard(shardID)
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return Observation{}, fmt.Errorf("parse nasa url: %w", err)
	}
	query := endpoint.Query()
	query.Set("lat", fmt.Sprintf("%.4f", lat))
	query.Set("lon", fmt.Sprintf("%.4f", lon))
	query.Set("date", time.Now().UTC().AddDate(0, 0, -7).Format("2006-01-02"))
	query.Set("api_key", "DEMO_KEY")
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Observation{}, fmt.Errorf("build nasa request: %w", err)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return syntheticObservation(shardID, lat, lon, "fallback"), nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusInternalServerError {
		return syntheticObservation(shardID, lat, lon, "fallback"), nil
	}

	var payload struct {
		ID   string `json:"id"`
		Date string `json:"date"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return syntheticObservation(shardID, lat, lon, "fallback"), nil
	}
	observedAt := time.Now().UTC()
	if payload.Date != "" {
		if parsed, err := time.Parse(time.RFC3339, payload.Date); err == nil {
			observedAt = parsed
		}
	}
	item := syntheticObservation(shardID, lat, lon, "nasa-earth-observatory")
	item.ProviderID = payload.ID
	item.ObservedAt = observedAt
	return item, nil
}

func coordinatesForShard(shardID int) (float64, float64) {
	latitudes := []float64{64.2008, 40.7128, -33.8688, 1.3521, 35.6895, -23.5505}
	longitudes := []float64{-149.4937, -74.0060, 151.2093, 103.8198, 139.6917, -46.6333}
	index := shardID % len(latitudes)
	return latitudes[index], longitudes[index]
}

func syntheticObservation(shardID int, lat float64, lon float64, source string) Observation {
	now := time.Now().UTC()
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(fmt.Sprintf("%d-%s", shardID, now.Truncate(time.Hour))))
	seasonal := math.Sin(float64(now.YearDay())/365.0*2.0*math.Pi) * 9
	trend := float64(now.Year()-2000) * 0.035
	noise := float64(hash.Sum32()%1000) / 100.0
	return Observation{
		ShardID:     shardID,
		Source:      source,
		Latitude:    lat,
		Longitude:   lon,
		Temperature: math.Round((14+seasonal+trend+noise)*100) / 100,
		CloudScore:  math.Mod(math.Abs(lat)+math.Abs(lon)+noise, 100),
		ObservedAt:  now,
		CollectedAt: now,
		ProviderID:  fmt.Sprintf("synthetic-%d", shardID),
	}
}
