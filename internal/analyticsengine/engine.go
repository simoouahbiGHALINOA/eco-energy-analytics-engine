package analyticsengine

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

var (
	ErrInvalidReading     = errors.New("invalid interval reading")
	ErrDuplicateInterval  = errors.New("duplicate meter interval")
	ErrOverlappingReading = errors.New("overlapping meter intervals")
)

// IntervalReading records energy measured over one non-overlapping meter interval.
type IntervalReading struct {
	MeterID         string
	Start           time.Time
	DurationMinutes int
	EnergyKWh       float64
	CarbonKgPerKWh  float64
}

// MeterSummary reports demand, energy, and estimated operational emissions.
type MeterSummary struct {
	MeterID         string
	IntervalCount   int
	EnergyKWh       float64
	ObservedHours   float64
	AverageDemandKW float64
	PeakDemandKW    float64
	LoadFactor      float64
	EmissionsKgCO2e float64
}

// Analyze validates interval readings and computes deterministic per-meter metrics.
func Analyze(readings []IntervalReading) ([]MeterSummary, error) {
	grouped := make(map[string][]IntervalReading)
	for _, reading := range readings {
		if err := validateReading(reading); err != nil {
			return nil, err
		}
		grouped[reading.MeterID] = append(grouped[reading.MeterID], reading)
	}

	meterIDs := make([]string, 0, len(grouped))
	for meterID := range grouped {
		meterIDs = append(meterIDs, meterID)
	}
	sort.Strings(meterIDs)

	summaries := make([]MeterSummary, 0, len(meterIDs))
	for _, meterID := range meterIDs {
		meterReadings := grouped[meterID]
		sort.Slice(meterReadings, func(i, j int) bool {
			if meterReadings[i].Start.Equal(meterReadings[j].Start) {
				return meterReadings[i].DurationMinutes < meterReadings[j].DurationMinutes
			}
			return meterReadings[i].Start.Before(meterReadings[j].Start)
		})

		summary := MeterSummary{MeterID: meterID}
		var observedHours float64
		var previousEnd time.Time
		for i, reading := range meterReadings {
			if i > 0 {
				if reading.Start.Equal(meterReadings[i-1].Start) {
					return nil, fmt.Errorf("%w: meter %q at %s", ErrDuplicateInterval, meterID, reading.Start.Format(time.RFC3339))
				}
				if reading.Start.Before(previousEnd) {
					return nil, fmt.Errorf("%w: meter %q at %s", ErrOverlappingReading, meterID, reading.Start.Format(time.RFC3339))
				}
			}

			intervalHours := float64(reading.DurationMinutes) / 60
			intervalDemandKW := reading.EnergyKWh / intervalHours
			emissions := reading.EnergyKWh * reading.CarbonKgPerKWh
			nextEnergy := summary.EnergyKWh + reading.EnergyKWh
			nextEmissions := summary.EmissionsKgCO2e + emissions
			nextObservedHours := observedHours + intervalHours
			if !finite(intervalDemandKW) || !finite(emissions) ||
				!finite(nextEnergy) || !finite(nextEmissions) || !finite(nextObservedHours) {
				return nil, fmt.Errorf("%w: calculated metrics overflow for meter %q", ErrInvalidReading, meterID)
			}

			summary.IntervalCount++
			summary.EnergyKWh = nextEnergy
			summary.EmissionsKgCO2e = nextEmissions
			observedHours = nextObservedHours
			if intervalDemandKW > summary.PeakDemandKW {
				summary.PeakDemandKW = intervalDemandKW
			}
			previousEnd = reading.Start.Add(time.Duration(reading.DurationMinutes) * time.Minute)
		}

		summary.ObservedHours = observedHours
		summary.AverageDemandKW = summary.EnergyKWh / observedHours
		if summary.PeakDemandKW > 0 {
			summary.LoadFactor = summary.AverageDemandKW / summary.PeakDemandKW
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func validateReading(reading IntervalReading) error {
	if reading.MeterID == "" || strings.TrimSpace(reading.MeterID) != reading.MeterID {
		return fmt.Errorf("%w: meter ID must be non-empty and have no surrounding whitespace", ErrInvalidReading)
	}
	if reading.Start.IsZero() {
		return fmt.Errorf("%w: meter %q has no interval start", ErrInvalidReading, reading.MeterID)
	}
	if reading.DurationMinutes < 1 || reading.DurationMinutes > 24*60 {
		return fmt.Errorf("%w: meter %q duration must be between 1 and 1440 minutes", ErrInvalidReading, reading.MeterID)
	}
	if !finite(reading.EnergyKWh) || reading.EnergyKWh < 0 {
		return fmt.Errorf("%w: meter %q energy must be finite and non-negative", ErrInvalidReading, reading.MeterID)
	}
	if !finite(reading.CarbonKgPerKWh) || reading.CarbonKgPerKWh < 0 {
		return fmt.Errorf("%w: meter %q carbon intensity must be finite and non-negative", ErrInvalidReading, reading.MeterID)
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
