package validation

import (
	"testing"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
)

func TestRangeValidatorBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		item    climate.Observation
		wantErr bool
	}{
		{
			name: "valid climate record",
			item: climate.Observation{
				Latitude:    90,
				Longitude:   180,
				Temperature: 30,
				CloudScore:  100,
				CollectedAt: time.Now().UTC(),
			},
		},
		{
			name: "invalid latitude",
			item: climate.Observation{
				Latitude:    91,
				Longitude:   0,
				Temperature: 10,
				CloudScore:  50,
				CollectedAt: time.Now().UTC(),
			},
			wantErr: true,
		},
		{
			name: "invalid temperature",
			item: climate.Observation{
				Latitude:    0,
				Longitude:   0,
				Temperature: 71,
				CloudScore:  50,
				CollectedAt: time.Now().UTC(),
			},
			wantErr: true,
		},
		{
			name: "future timestamp",
			item: climate.Observation{
				Latitude:    0,
				Longitude:   0,
				Temperature: 20,
				CloudScore:  50,
				CollectedAt: time.Now().UTC().Add(2 * time.Minute),
			},
			wantErr: true,
		},
	}

	validator := RangeValidator{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.item)
			if tt.wantErr && err == nil {
				t.Fatalf("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected valid record, got %v", err)
			}
		})
	}
}
