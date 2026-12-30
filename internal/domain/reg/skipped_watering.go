package reg

import "time"

type SkippedWatering struct {
	at       time.Time
	reason   string
	moisture *float64
}

func NewSkippedWatering(zone Zone, at time.Time, reason string, voltage *float64) SkippedWatering {
	return SkippedWatering{at: at, reason: reason, moisture: zone.optionalPercent(voltage, at)}
}

func (s SkippedWatering) At() time.Time {
	return s.at
}

func (s SkippedWatering) Reason() string {
	return s.reason
}

func (s SkippedWatering) Moisture() *float64 {
	return s.moisture
}
