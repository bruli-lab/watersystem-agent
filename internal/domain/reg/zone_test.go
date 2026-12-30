package reg_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
)

func TestZone_Percent(t *testing.T) {
	t.Parallel()
	noon := fixtures.Noon()
	recalibrated := fixtures.ZoneBuilder{Calibrations: []reg.Calibration{
		fixtures.CalibrationBuilder{ValidFrom: &noon, V40: new(2.0), V100: new(1.0)}.Build(t),
		fixtures.CalibrationBuilder{V40: new(3.0), V100: new(1.0)}.Build(t),
	}}.Build(t)
	tests := []struct {
		name            string
		zone            reg.Zone
		voltage         float64
		at              time.Time
		expectedPercent float64
		expectedOK      bool
	}{
		{name: "with the v40 voltage, then it returns 40 %", voltage: fixtures.V40, at: noon, expectedPercent: 40, expectedOK: true},
		{name: "with the v100 voltage, then it returns 100 %", voltage: fixtures.V100, at: noon, expectedPercent: 100, expectedOK: true},
		{
			name:    "with a middle voltage, then it returns the middle percent",
			voltage: 1.386, at: noon, expectedPercent: 70, expectedOK: true,
		},
		{name: "with a voltage under the valid range, then it is not valid", voltage: 0.49, at: noon},
		{name: "with a voltage over the valid range, then it is not valid", voltage: 3.31, at: noon},
		{name: "before the first calibration, then it is not valid", voltage: 1.4, at: noon.AddDate(-1, 0, 0)},
		{
			name: "just before a new calibration, then it uses the old one",
			zone: recalibrated, voltage: 3, at: noon.Add(-time.Second), expectedPercent: 40, expectedOK: true,
		},
		{
			name: "from the date of a new calibration, then it uses the new one",
			zone: recalibrated, voltage: 2, at: noon, expectedPercent: 40, expectedOK: true,
		},
	}
	for _, tt := range tests {
		t.Run(`Given a Zone,
		when Percent method is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			zone := tt.zone
			if zone.Name() == "" {
				zone = fixtures.ZoneBuilder{}.Build(t)
			}
			percent, ok := zone.Percent(tt.voltage, tt.at)
			require.Equal(t, tt.expectedOK, ok)
			require.InDelta(t, tt.expectedPercent, percent, 0.001)
		})
	}
}

func TestZone_Measurements(t *testing.T) {
	t.Parallel()
	t.Run(`Given a Zone whose sensor was replaced,
	when Measurements method is called,
	then it returns each sensor once`, func(t *testing.T) {
		t.Parallel()
		later := fixtures.Noon()
		evenLater := later.AddDate(0, 0, 1)
		zone := fixtures.ZoneBuilder{Calibrations: []reg.Calibration{
			fixtures.CalibrationBuilder{Measurement: new("old")}.Build(t),
			fixtures.CalibrationBuilder{Measurement: new("new"), ValidFrom: &later}.Build(t),
			fixtures.CalibrationBuilder{Measurement: new("new"), ValidFrom: &evenLater}.Build(t),
		}}.Build(t)
		require.Equal(t, []string{"old", "new"}, zone.Measurements())
	})
}

func TestNewCalibration(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		validFrom   time.Time
		v40, v100   float64
		measurement string
	}{
		{name: "without a date", v40: 2, v100: 1, measurement: "m"},
		{name: "with v40 equal to v100", validFrom: fixtures.Noon(), v40: 1, v100: 1, measurement: "m"},
		{name: "with v100 equal to zero", validFrom: fixtures.Noon(), v40: 1, measurement: "m"},
		{name: "without a measurement", validFrom: fixtures.Noon(), v40: 2, v100: 1},
	}
	for _, tt := range tests {
		t.Run(`Given the data of a calibration,
		when NewCalibration is called `+tt.name+`,
		then it returns an invalid calibration error`, func(t *testing.T) {
			t.Parallel()
			_, err := reg.NewCalibration(tt.validFrom, tt.v40, tt.v100, tt.measurement)
			require.ErrorIs(t, err, reg.ErrInvalidCalibration)
		})
	}
}

func TestZones(t *testing.T) {
	t.Parallel()
	zone := fixtures.ZoneBuilder{}.Build(t)
	t.Run(`Given a zone without name or calibrations, when NewZone is called, then it returns an error`, func(t *testing.T) {
		t.Parallel()
		_, err := reg.NewZone("", []reg.Calibration{fixtures.CalibrationBuilder{}.Build(t)})
		require.ErrorIs(t, err, reg.ErrInvalidZone)
		_, err = reg.NewZone("zone", nil)
		require.ErrorIs(t, err, reg.ErrInvalidZone)
	})
	t.Run(`Given no zones, when NewZones is called, then it returns an error`, func(t *testing.T) {
		t.Parallel()
		_, err := reg.NewZones(nil)
		require.ErrorIs(t, err, reg.ErrInvalidZone)
	})
	t.Run(`Given two zones with the same name, when NewZones is called, then it returns an error`, func(t *testing.T) {
		t.Parallel()
		_, err := reg.NewZones([]reg.Zone{zone, zone})
		require.ErrorIs(t, err, reg.ErrDuplicatedZone)
	})
	t.Run(`Given Zones, when Find is called, then it returns the zone or a not found error`, func(t *testing.T) {
		t.Parallel()
		zones, err := reg.NewZones([]reg.Zone{zone})
		require.NoError(t, err)
		require.Equal(t, []string{fixtures.ZoneName}, zones.Names())
		found, err := zones.Find(fixtures.ZoneName)
		require.NoError(t, err)
		require.Equal(t, zone, found)
		_, err = zones.Find("unknown")
		require.ErrorIs(t, err, reg.ErrZoneNotFound)
	})
}
