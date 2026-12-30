package reg_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
)

func fullPeriod(voltage float64) []reg.SensorReading {
	var readings []reg.SensorReading
	for at := fixtures.Noon(); at.Before(fixtures.Noon().Add(3 * time.Hour)); at = at.Add(reg.ReadingWindow) {
		readings = append(readings, fixtures.SensorReadingBuilder{At: &at, Voltage: &voltage}.Build())
	}
	return readings
}

func TestSummary_Alerts(t *testing.T) {
	t.Parallel()
	const normal, soaked, dry = 1.4, 1.056, 1.5
	tests := []struct {
		name     string
		readings []reg.SensorReading
		skipped  string
		expected []reg.Alert
	}{
		{name: "with normal readings, then it returns none", readings: fullPeriod(normal), skipped: "raining"},
		{name: "without readings, then it says only that", skipped: "prediction_error", expected: []reg.Alert{reg.AlertNoReadings}},
		{name: "with a silent sensor, then it returns the gaps", readings: fullPeriod(normal)[:4], expected: []reg.Alert{reg.AlertGaps}},
		{
			name: "with every reading over 100 %, then it returns over saturation", readings: fullPeriod(soaked),
			expected: []reg.Alert{reg.AlertOverSaturation},
		},
		{name: "with dry soil, then it returns dry", readings: fullPeriod(dry), expected: []reg.Alert{reg.AlertDry}},
		{
			name: "with suspicious readings, then it returns them", readings: fullPeriod(normal), skipped: "soil_measure_suspicious",
			expected: []reg.Alert{reg.AlertSuspiciousReadings},
		},
		{
			name: "with a failing model, then it returns a model error", readings: fullPeriod(normal), skipped: "prediction_error",
			expected: []reg.Alert{reg.AlertModelError},
		},
	}
	for _, tt := range tests {
		t.Run(`Given a Summary,
		when Alerts is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			zone := fixtures.ZoneBuilder{}.Build(t)
			summary := reg.NewSummary(zone, fixtures.PeriodBuilder{}.Build(t), &reg.SummaryData{
				Moistures: reg.NewMoistures(zone, tt.readings),
				Skipped:   []reg.SkippedWatering{reg.NewSkippedWatering(zone, fixtures.Noon(), tt.skipped, nil)},
			})
			require.Equal(t, tt.expected, summary.Alerts())
			report := reg.NewReport([]*reg.Summary{summary}, nil, nil)
			require.Equal(t, len(tt.expected) > 0, report.NeedsAttention())
		})
	}
	t.Run(`Given a Report with a zone that could not be read,
	when NeedsAttention is called,
	then it returns true`, func(t *testing.T) {
		t.Parallel()
		require.True(t, reg.NewReport(nil, []string{fixtures.ZoneName}, nil).NeedsAttention())
	})
}
