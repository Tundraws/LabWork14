package validation

import (
	"fmt"
	"time"

	"github.com/Tundraws/LabWork14/src/go-collector/internal/climate"
)

type Validator interface {
	Validate(climate.Observation) error
}

type RangeValidator struct{}

func (RangeValidator) Validate(item climate.Observation) error {
	if item.Latitude < -90 || item.Latitude > 90 {
		return fmt.Errorf("latitude out of range")
	}
	if item.Longitude < -180 || item.Longitude > 180 {
		return fmt.Errorf("longitude out of range")
	}
	if item.Temperature < -90 || item.Temperature > 70 {
		return fmt.Errorf("temperature out of climate range")
	}
	if item.CloudScore < 0 || item.CloudScore > 100 {
		return fmt.Errorf("cloud score out of range")
	}
	if item.CollectedAt.IsZero() || item.CollectedAt.After(time.Now().UTC().Add(time.Minute)) {
		return fmt.Errorf("collected_at is invalid")
	}
	return nil
}
