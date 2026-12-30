package fixtures

import (
	"testing"
	"time"

	"github.com/bruli-lab/go-core/fixtures"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const (
	ZoneName    = "Bonsai big"
	Measurement = "sensor.big_voltage"
	V40         = 1.472
	V100        = 1.300
)

func Noon() time.Time {
	return time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)
}

type CalibrationBuilder struct {
	ValidFrom   *time.Time
	V40, V100   *float64
	Measurement *string
}

func (b CalibrationBuilder) Build(t testing.TB) reg.Calibration {
	t.Helper()
	calibration, err := reg.NewCalibration(
		fixtures.SetData(time.Date(2026, time.April, 17, 0, 0, 0, 0, time.UTC), b.ValidFrom),
		fixtures.SetData(V40, b.V40),
		fixtures.SetData(V100, b.V100),
		fixtures.SetData(Measurement, b.Measurement),
	)
	require.NoError(t, err)
	return calibration
}

type ZoneBuilder struct {
	Name         *string
	Calibrations []reg.Calibration
}

func (b ZoneBuilder) Build(t testing.TB) reg.Zone {
	t.Helper()
	calibrations := b.Calibrations
	if calibrations == nil {
		calibrations = []reg.Calibration{CalibrationBuilder{}.Build(t)}
	}
	zone, err := reg.NewZone(fixtures.SetData(ZoneName, b.Name), calibrations)
	require.NoError(t, err)
	return zone
}

type PeriodBuilder struct {
	From, To *time.Time
}

func (b PeriodBuilder) Build(t testing.TB) reg.Period {
	t.Helper()
	period, err := reg.NewPeriod(
		fixtures.SetData(Noon(), b.From),
		fixtures.SetData(Noon().Add(3*time.Hour), b.To),
	)
	require.NoError(t, err)
	return period
}

type SensorReadingBuilder struct {
	Measurement *string
	Voltage     *float64
	At          *time.Time
}

func (b SensorReadingBuilder) Build() reg.SensorReading {
	return reg.NewSensorReading(
		fixtures.SetData(Measurement, b.Measurement),
		fixtures.SetData(V40, b.Voltage),
		fixtures.SetData(Noon(), b.At),
	)
}

type PredictionBuilder struct {
	At          *time.Time
	Reason      *string
	NotExecuted bool
}

func (b PredictionBuilder) Build(t testing.TB) reg.Prediction {
	t.Helper()
	return reg.NewPrediction(ZoneBuilder{}.Build(t), &reg.PredictionRecord{
		At:                fixtures.SetData(Noon(), b.At),
		Reason:            fixtures.SetData("model", b.Reason),
		Executed:          !b.NotExecuted,
		VoltageBefore:     V40,
		VoltageAfter:      new(V100),
		ReachedTarget:     new(true),
		PredictedDuration: 25 * time.Second,
	})
}
