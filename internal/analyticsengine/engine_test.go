package analyticsengine

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestAnalyzeComputesPerMeterDemandAndEmissions(t *testing.T) {
	start := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
	summaries, err := Analyze([]IntervalReading{
		{MeterID: "campus-west", Start: start, DurationMinutes: 15, EnergyKWh: 4.5, CarbonKgPerKWh: 0.3},
		{MeterID: "campus-east", Start: start.Add(15 * time.Minute), DurationMinutes: 15, EnergyKWh: 22.5, CarbonKgPerKWh: 0.25},
		{MeterID: "campus-east", Start: start, DurationMinutes: 15, EnergyKWh: 18, CarbonKgPerKWh: 0.25},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 2 || summaries[0].MeterID != "campus-east" || summaries[1].MeterID != "campus-west" {
		t.Fatalf("summaries are not deterministically ordered: %#v", summaries)
	}
	east := summaries[0]
	if east.IntervalCount != 2 || east.EnergyKWh != 40.5 || east.ObservedHours != 0.5 {
		t.Fatalf("unexpected energy totals: %#v", east)
	}
	if east.AverageDemandKW != 81 || east.PeakDemandKW != 90 || math.Abs(east.LoadFactor-0.9) > 1e-12 {
		t.Fatalf("unexpected demand metrics: %#v", east)
	}
	if east.EmissionsKgCO2e != 10.125 {
		t.Fatalf("emissions = %v, want 10.125 kg CO2e", east.EmissionsKgCO2e)
	}
}

func TestAnalyzeAcceptsEmptyInput(t *testing.T) {
	summaries, err := Analyze(nil)
	if err != nil || len(summaries) != 0 {
		t.Fatalf("Analyze(nil) = %#v, %v; want empty summaries without error", summaries, err)
	}
}

func TestAnalyzeRejectsInvalidAndNonFiniteValues(t *testing.T) {
	start := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
	cases := []IntervalReading{
		{MeterID: "meter", Start: start, DurationMinutes: 0},
		{MeterID: "meter", Start: start, DurationMinutes: 15, EnergyKWh: -1},
		{MeterID: "meter", Start: start, DurationMinutes: 15, EnergyKWh: math.NaN()},
		{MeterID: "meter", Start: start, DurationMinutes: 15, CarbonKgPerKWh: math.Inf(1)},
		{MeterID: " meter", Start: start, DurationMinutes: 15},
	}
	for _, reading := range cases {
		if _, err := Analyze([]IntervalReading{reading}); !errors.Is(err, ErrInvalidReading) {
			t.Errorf("Analyze(%#v) error = %v, want ErrInvalidReading", reading, err)
		}
	}
}

func TestAnalyzeRejectsDuplicateAndOverlappingIntervalsPerMeter(t *testing.T) {
	start := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		readings []IntervalReading
		wantErr  error
	}{
		{
			name: "same start",
			readings: []IntervalReading{
				{MeterID: "meter", Start: start, DurationMinutes: 15},
				{MeterID: "meter", Start: start, DurationMinutes: 30},
			},
			wantErr: ErrDuplicateInterval,
		},
		{
			name: "overlap",
			readings: []IntervalReading{
				{MeterID: "meter", Start: start, DurationMinutes: 30},
				{MeterID: "meter", Start: start.Add(15 * time.Minute), DurationMinutes: 15},
			},
			wantErr: ErrOverlappingReading,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := Analyze(testCase.readings); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Analyze() error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestAnalyzeRejectsMetricOverflow(t *testing.T) {
	reading := IntervalReading{
		MeterID: "meter", Start: time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC),
		DurationMinutes: 1, EnergyKWh: math.MaxFloat64,
	}
	if _, err := Analyze([]IntervalReading{reading}); !errors.Is(err, ErrInvalidReading) {
		t.Fatalf("Analyze() error = %v, want overflow validation error", err)
	}
}
