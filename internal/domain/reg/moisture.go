package reg

import "time"

const (
	ReadingWindow    = 15 * time.Minute
	MaxSensorSilence = 40 * time.Minute

	saturationPercent = 100
	dryPercent        = 40
)

type SensorReading struct {
	measurement string
	voltage     float64
	at          time.Time
}

func NewSensorReading(measurement string, voltage float64, at time.Time) SensorReading {
	return SensorReading{measurement: measurement, voltage: voltage, at: at}
}

type Moisture struct {
	percent float64
	at      time.Time
}

func (m Moisture) Percent() float64 {
	return m.percent
}

func (m Moisture) At() time.Time {
	return m.at
}

func (m Moisture) end() time.Time {
	return m.at.Add(ReadingWindow)
}

type Moistures []Moisture

func NewMoistures(zone Zone, readings []SensorReading) Moistures {
	moistures := make(Moistures, 0, len(readings))
	for _, r := range readings {
		calibration, ok := zone.calibrationAt(r.at)
		if !ok || calibration.measurement != r.measurement {
			continue
		}
		if percent, ok := zone.Percent(r.voltage, r.at); ok {
			moistures = append(moistures, Moisture{percent: percent, at: r.at})
		}
	}
	return moistures
}

func (m Moistures) Within(period Period) Moistures {
	return within(m, period)
}

func (m Moistures) Before(at time.Time) *float64 {
	var last *float64
	for _, moisture := range m {
		if moisture.end().After(at) {
			break
		}
		if at.Sub(moisture.end()) <= MaxSensorSilence {
			last = &moisture.percent
		}
	}
	return last
}

func (m Moistures) Gaps(period Period) []Period {
	var gaps []Period
	last := period.from
	for _, moisture := range m {
		if moisture.at.Sub(last) > MaxSensorSilence {
			gaps = append(gaps, Period{from: last, to: moisture.at})
		}
		last = moisture.end()
	}
	if period.to.Sub(last) > MaxSensorSilence {
		gaps = append(gaps, Period{from: last, to: period.to})
	}
	return gaps
}

func (m Moistures) AlwaysOverSaturation() bool {
	for _, moisture := range m {
		if moisture.percent <= saturationPercent {
			return false
		}
	}
	return len(m) > 0
}

type timed interface {
	At() time.Time
}

func within[S ~[]T, T timed](items S, period Period) S {
	var inside S
	for _, item := range items {
		if period.Contains(item.At()) {
			inside = append(inside, item)
		}
	}
	return inside
}
