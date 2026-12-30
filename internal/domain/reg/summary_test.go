package reg_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
)

func readingAt(at time.Time) reg.SensorReading {
	return fixtures.SensorReadingBuilder{At: &at}.Build()
}

func TestNewPeriod(t *testing.T) {
	t.Parallel()
	t.Run(`Given an end that is not after the start,
	when NewPeriod is called,
	then it returns an invalid period error`, func(t *testing.T) {
		t.Parallel()
		_, err := reg.NewPeriod(fixtures.Noon(), fixtures.Noon())
		require.ErrorIs(t, err, reg.ErrInvalidPeriod)
	})
	t.Run(`Given a Period,
	when Contains is called,
	then the start is inside and the end is not`, func(t *testing.T) {
		t.Parallel()
		period := fixtures.PeriodBuilder{}.Build(t)
		require.True(t, period.Contains(period.From()))
		require.False(t, period.Contains(period.To()))
	})
}

func TestNewMoistures(t *testing.T) {
	t.Parallel()
	t.Run(`Given readings of another sensor, broken or not calibrated,
	when NewMoistures is called,
	then it only keeps the valid ones`, func(t *testing.T) {
		t.Parallel()
		uncalibrated := fixtures.Noon().AddDate(-1, 0, 0)
		moistures := reg.NewMoistures(fixtures.ZoneBuilder{}.Build(t), []reg.SensorReading{
			fixtures.SensorReadingBuilder{}.Build(),
			fixtures.SensorReadingBuilder{Measurement: new("another")}.Build(),
			fixtures.SensorReadingBuilder{Voltage: new(0.02)}.Build(),
			fixtures.SensorReadingBuilder{At: &uncalibrated}.Build(),
		})
		require.Len(t, moistures, 1)
		require.InDelta(t, 40, moistures[0].Percent(), 0.001)
	})
}

func TestMoistures_Gaps(t *testing.T) {
	t.Parallel()
	noon := fixtures.Noon()
	end := noon.Add(3 * time.Hour)
	gap := func(from, to time.Duration) reg.Period {
		start, stop := noon.Add(from), noon.Add(to)
		return fixtures.PeriodBuilder{From: &start, To: &stop}.Build(t)
	}
	tests := []struct {
		name     string
		readings []reg.SensorReading
		expected []reg.Period
	}{
		{name: "without readings, then the whole period is a gap", expected: []reg.Period{gap(0, 3*time.Hour)}},
		{
			name: "with silences longer than 40 minutes, then it returns them",
			readings: []reg.SensorReading{
				readingAt(noon), readingAt(noon.Add(15 * time.Minute)), readingAt(noon.Add(2 * time.Hour)),
			},
			expected: []reg.Period{gap(30*time.Minute, 2*time.Hour), gap(135*time.Minute, 3*time.Hour)},
		},
		{
			name: "with a silence of exactly 40 minutes, then it is not a gap",
			readings: []reg.SensorReading{
				readingAt(end.Add(-165 * time.Minute)), readingAt(end.Add(-110 * time.Minute)), readingAt(end.Add(-55 * time.Minute)),
			},
		},
	}
	for _, tt := range tests {
		t.Run(`Given Moistures, when Gaps is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			moistures := reg.NewMoistures(fixtures.ZoneBuilder{}.Build(t), tt.readings)
			require.Equal(t, tt.expected, moistures.Gaps(gap(0, 3*time.Hour)))
		})
	}
}

func TestWaterings_Explain(t *testing.T) {
	t.Parallel()
	noon := fixtures.Noon()
	zone := fixtures.ZoneBuilder{}.Build(t)
	t.Run(`Given two close waterings and one prediction,
	when Explain is called,
	then the closest watering keeps the prediction and the input does not change`, func(t *testing.T) {
		t.Parallel()
		waterings := reg.Waterings{
			reg.NewWatering(noon.Add(2*time.Minute), 20*time.Second), reg.NewWatering(noon, 25*time.Second),
		}
		explained := waterings.Explain(nil, []reg.Prediction{fixtures.PredictionBuilder{}.Build(t)})
		require.Nil(t, explained[0].Prediction())
		require.Equal(t, "model", explained[1].Prediction().Reason())
		require.Nil(t, waterings[1].Prediction())
	})
	t.Run(`Given predictions that were not executed or are too far,
	when Explain is called,
	then the watering has no prediction`, func(t *testing.T) {
		t.Parallel()
		tooFar := noon.Add(reg.PredictionMatchWindow + time.Second)
		explained := reg.Waterings{reg.NewWatering(noon, time.Second)}.Explain(nil, []reg.Prediction{
			fixtures.PredictionBuilder{NotExecuted: true}.Build(t), fixtures.PredictionBuilder{At: &tooFar}.Build(t),
		})
		require.Nil(t, explained[0].Prediction())
	})
	t.Run(`Given a reading before the watering, another during it and an old one,
	when Explain is called,
	then only the fresh previous reading is the moisture before`, func(t *testing.T) {
		t.Parallel()
		before := noon.Add(-30 * time.Minute)
		moistures := reg.NewMoistures(zone, []reg.SensorReading{
			readingAt(before), fixtures.SensorReadingBuilder{At: &noon, Voltage: new(fixtures.V100)}.Build(),
		})
		explained := reg.Waterings{
			reg.NewWatering(noon, time.Second), reg.NewWatering(noon.Add(5*time.Hour), time.Second),
		}.Explain(moistures, nil)
		require.InDelta(t, 40, *explained[0].MoistureBefore(), 0.001)
		require.Nil(t, explained[1].MoistureBefore())
	})
}

func TestNewSummary(t *testing.T) {
	t.Parallel()
	t.Run(`Given readings and predictions from just before the period,
	when NewSummary is called,
	then they explain the waterings but are not part of the summary`, func(t *testing.T) {
		t.Parallel()
		zone, period := fixtures.ZoneBuilder{}.Build(t), fixtures.PeriodBuilder{}.Build(t)
		readingTime, predictionTime := period.From().Add(-20*time.Minute), period.From().Add(-time.Second)
		summary := reg.NewSummary(zone, period, &reg.SummaryData{
			Moistures:   reg.NewMoistures(zone, []reg.SensorReading{readingAt(readingTime)}),
			Waterings:   reg.Waterings{reg.NewWatering(period.From(), time.Second)},
			Predictions: []reg.Prediction{fixtures.PredictionBuilder{At: &predictionTime}.Build(t)},
		})
		require.Equal(t, fixtures.ZoneName, summary.Zone())
		require.Empty(t, summary.Moistures())
		require.Empty(t, summary.Predictions())
		require.Equal(t, []reg.Period{period}, summary.Gaps())
		require.NotNil(t, summary.Waterings()[0].MoistureBefore())
		require.NotNil(t, summary.Waterings()[0].Prediction())
	})
}

func TestNewSkippedWatering(t *testing.T) {
	t.Parallel()
	t.Run(`Given a skipped watering with and without a valid voltage,
	when NewSkippedWatering is called,
	then the moisture is a percent or is unknown`, func(t *testing.T) {
		t.Parallel()
		zone := fixtures.ZoneBuilder{}.Build(t)
		require.InDelta(t, 100, *reg.NewSkippedWatering(zone, fixtures.Noon(), "raining", new(fixtures.V100)).Moisture(), 0.001)
		require.Nil(t, reg.NewSkippedWatering(zone, fixtures.Noon(), "raining", nil).Moisture())
		require.Nil(t, reg.NewSkippedWatering(zone, fixtures.Noon(), "raining", new(0.0)).Moisture())
	})
}

func TestMoistures_AlwaysOverSaturation(t *testing.T) {
	t.Parallel()
	soaked := fixtures.SensorReadingBuilder{Voltage: new(1.056)}.Build()
	tests := []struct {
		name     string
		readings []reg.SensorReading
		expected bool
	}{
		{name: "without readings, then it returns false"},
		{name: "with every reading over 100 %, then it returns true", readings: []reg.SensorReading{soaked, soaked}, expected: true},
		{name: "with a normal reading, then it returns false", readings: []reg.SensorReading{soaked, readingAt(fixtures.Noon())}},
	}
	for _, tt := range tests {
		t.Run(`Given Moistures, when AlwaysOverSaturation is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.expected, reg.NewMoistures(fixtures.ZoneBuilder{}.Build(t), tt.readings).AlwaysOverSaturation())
		})
	}
}

func TestSkippedWatering_Meaning(t *testing.T) {
	t.Parallel()
	t.Run(`Given a known and an unknown reason,
	when Meaning is called,
	then only the known one has a meaning`, func(t *testing.T) {
		t.Parallel()
		zone := fixtures.ZoneBuilder{}.Build(t)
		require.NotEmpty(t, reg.NewSkippedWatering(zone, fixtures.Noon(), "raining", nil).Meaning())
		require.Empty(t, reg.NewSkippedWatering(zone, fixtures.Noon(), "new_reason", nil).Meaning())
	})
}
