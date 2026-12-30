package reg

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	MinValidVoltage = 0.5
	MaxValidVoltage = 3.3
)

var (
	ErrInvalidCalibration = errors.New("v40 must be greater than v100, and both need a measurement and a date")
	ErrInvalidZone        = errors.New("a zone needs a name and at least one calibration")
	ErrDuplicatedZone     = errors.New("duplicated zone")
	ErrZoneNotFound       = errors.New("zone not found")
)

type Calibration struct {
	validFrom   time.Time
	v40, v100   float64
	measurement string
}

func NewCalibration(validFrom time.Time, v40, v100 float64, measurement string) (Calibration, error) {
	if validFrom.IsZero() || v100 <= 0 || v40 <= v100 || measurement == "" {
		return Calibration{}, ErrInvalidCalibration
	}
	return Calibration{validFrom: validFrom, v40: v40, v100: v100, measurement: measurement}, nil
}

func (c Calibration) percent(voltage float64) float64 {
	return 100 - (voltage-c.v100)*60/(c.v40-c.v100)
}

type Zone struct {
	name         string
	calibrations []Calibration
}

func NewZone(name string, calibrations []Calibration) (Zone, error) {
	if name == "" || len(calibrations) == 0 {
		return Zone{}, ErrInvalidZone
	}
	sorted := slices.SortedFunc(slices.Values(calibrations), func(a, b Calibration) int {
		return a.validFrom.Compare(b.validFrom)
	})
	return Zone{name: name, calibrations: sorted}, nil
}

func (z Zone) Name() string {
	return z.name
}

func (z Zone) Measurements() []string {
	measurements := make([]string, 0, len(z.calibrations))
	for _, c := range z.calibrations {
		if !slices.Contains(measurements, c.measurement) {
			measurements = append(measurements, c.measurement)
		}
	}
	return measurements
}

func (z Zone) Percent(voltage float64, at time.Time) (float64, bool) {
	calibration, ok := z.calibrationAt(at)
	if !ok || voltage < MinValidVoltage || voltage > MaxValidVoltage {
		return 0, false
	}
	return calibration.percent(voltage), true
}

func (z Zone) calibrationAt(at time.Time) (Calibration, bool) {
	for _, c := range slices.Backward(z.calibrations) {
		if !c.validFrom.After(at) {
			return c, true
		}
	}
	return Calibration{}, false
}

func (z Zone) optionalPercent(voltage *float64, at time.Time) *float64 {
	if voltage == nil {
		return nil
	}
	percent, ok := z.Percent(*voltage, at)
	if !ok {
		return nil
	}
	return &percent
}

type Zones []Zone

func NewZones(zones []Zone) (Zones, error) {
	if len(zones) == 0 {
		return nil, ErrInvalidZone
	}
	names := make(map[string]struct{}, len(zones))
	for _, zone := range zones {
		if _, ok := names[zone.name]; ok {
			return nil, fmt.Errorf("%w: %q", ErrDuplicatedZone, zone.name)
		}
		names[zone.name] = struct{}{}
	}
	return zones, nil
}

func (z Zones) Find(name string) (Zone, error) {
	for _, zone := range z {
		if zone.name == name {
			return zone, nil
		}
	}
	return Zone{}, fmt.Errorf("%w: %q", ErrZoneNotFound, name)
}

func (z Zones) Names() []string {
	names := make([]string, len(z))
	for i, zone := range z {
		names[i] = zone.name
	}
	return names
}
