# eco-energy-analytics-engine

Offline interval-meter analytics for energy teams. The Go library validates meter intervals and calculates per-meter energy, observed average demand, peak interval demand, load factor, and estimated operational emissions.

## What it does

- Accepts interval energy in kWh, interval duration, and kg CO2e/kWh intensity.
- Rejects malformed, duplicate, or overlapping intervals for the same meter.
- Produces deterministic per-meter summaries, regardless of input order.
- Uses only synthetic readings in the demo; there are no network, database, or utility-meter connections.

## Run the demo

Requires Go 1.25 or newer:

```powershell
go run ./cmd/demo
```

The demo summarizes two synthetic campus meters and prints energy, demand, load factor, and emissions estimates.

## Use the library

```go
start := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
summaries, err := analyticsengine.Analyze([]analyticsengine.IntervalReading{
    {
        MeterID: "campus-east", Start: start, DurationMinutes: 15,
        EnergyKWh: 18, CarbonKgPerKWh: 0.25,
    },
})
```

`AverageDemandKW` is total interval energy divided by total observed interval hours; gaps are not counted as observed time. `PeakDemandKW` is the maximum interval-average demand. `LoadFactor` is average divided by peak demand (zero when peak is zero). Emissions are an estimate based on each reading's supplied carbon intensity, not a measured emissions inventory.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Documentation

See [architecture](docs/architecture.md) for calculation and validation behavior, and the [interactive offline meter dashboard](docs/index.html) for a synthetic example.
