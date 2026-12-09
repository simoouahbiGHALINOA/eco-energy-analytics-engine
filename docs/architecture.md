# Architecture

## Purpose and boundaries

`internal/analyticsengine` is a deterministic, offline library for aggregating energy interval readings. `cmd/demo` supplies a small synthetic campus dataset. The project does not connect to meters, forecast services, a grid operator, or a database.

## Data flow

1. A caller provides `IntervalReading` values with meter ID, interval start, duration in minutes, energy in kWh, and carbon intensity in kg CO2e/kWh.
2. `Analyze` validates IDs, timestamps, durations, finite non-negative measurements, and each meter's interval ordering.
3. Per-meter readings are sorted by start time. Duplicate starts and overlapping intervals fail the complete analysis rather than producing partial or double-counted results.
4. `MeterSummary` values are returned in meter-ID order.

## Metrics

- Interval demand is `EnergyKWh / (DurationMinutes / 60)`.
- Average demand is total energy divided by the sum of observed interval durations. Unobserved gaps are excluded.
- Peak demand is the largest interval-average demand.
- Load factor is average demand divided by peak demand; it is zero when peak demand is zero.
- Estimated emissions are the sum of `EnergyKWh * CarbonKgPerKWh` for each interval.

Inputs are bounded to 1–1440 minutes and checked for NaN, infinity, negative values, and arithmetic overflow. The calculations do not normalize time zones; `time.Time` comparisons use absolute instants. A caller is responsible for supplying appropriately aligned intervals and representative carbon-intensity factors.

## Components and verification

- `internal/analyticsengine/engine.go`: input validation, overlap detection, aggregation, and deterministic output.
- `internal/analyticsengine/engine_test.go`: metric, ordering, empty-input, validation, overlap, duplicate, and overflow tests.
- `cmd/demo/main.go`: reproducible synthetic example.
- `index.html`: self-contained static illustration; it runs without a backend or external assets.
- `.github/workflows/pages.yml`: uploads `docs/` and deploys it to GitHub Pages on pushes to `main` and manual dispatch.
