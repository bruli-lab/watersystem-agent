package reg

import "slices"

type Alert int

const (
	AlertNoReadings Alert = iota + 1
	AlertGaps
	AlertOverSaturation
	AlertDry
	AlertSuspiciousReadings
	AlertModelError
)

func (s *Summary) Alerts() []Alert {
	moistures := s.data.Moistures
	if len(moistures) == 0 {
		return []Alert{AlertNoReadings}
	}
	var alerts []Alert
	if len(s.gaps) > 0 {
		alerts = append(alerts, AlertGaps)
	}
	if moistures.AlwaysOverSaturation() {
		alerts = append(alerts, AlertOverSaturation)
	}
	if moistures[len(moistures)-1].percent < dryPercent {
		alerts = append(alerts, AlertDry)
	}
	if s.skippedBecause("soil_measure_suspicious") {
		alerts = append(alerts, AlertSuspiciousReadings)
	}
	if s.skippedBecause("prediction_error") {
		alerts = append(alerts, AlertModelError)
	}
	return alerts
}

func (s *Summary) skippedBecause(reason string) bool {
	return slices.ContainsFunc(s.data.Skipped, func(skipped SkippedWatering) bool { return skipped.reason == reason })
}

type Report struct {
	summaries   []*Summary
	unreadZones []string
	forecast    []Forecast
}

func NewReport(summaries []*Summary, unreadZones []string, forecast []Forecast) *Report {
	return &Report{summaries: summaries, unreadZones: unreadZones, forecast: forecast}
}

func (r *Report) Summaries() []*Summary {
	return r.summaries
}

func (r *Report) UnreadZones() []string {
	return r.unreadZones
}

func (r *Report) Forecast() []Forecast {
	return r.forecast
}

func (r *Report) NeedsAttention() bool {
	return len(r.unreadZones) > 0 || slices.ContainsFunc(r.summaries, func(s *Summary) bool { return len(s.Alerts()) > 0 })
}
