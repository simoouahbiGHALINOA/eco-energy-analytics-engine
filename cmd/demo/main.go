package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-energy-analytics-engine/internal/analyticsengine"
)

func main() {
	start := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
	summaries, err := analyticsengine.Analyze([]analyticsengine.IntervalReading{
		{MeterID: "campus-east", Start: start, DurationMinutes: 15, EnergyKWh: 18, CarbonKgPerKWh: 0.25},
		{MeterID: "campus-east", Start: start.Add(15 * time.Minute), DurationMinutes: 15, EnergyKWh: 22.5, CarbonKgPerKWh: 0.25},
		{MeterID: "campus-west", Start: start, DurationMinutes: 15, EnergyKWh: 4.5, CarbonKgPerKWh: 0.3},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, summary := range summaries {
		fmt.Printf(
			"%s: %.1f kWh, average %.1f kW, peak %.1f kW, load factor %.2f, %.3f kg CO2e\n",
			summary.MeterID, summary.EnergyKWh, summary.AverageDemandKW,
			summary.PeakDemandKW, summary.LoadFactor, summary.EmissionsKgCO2e,
		)
	}
}
