package cli

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type summaryView struct {
	summary  *reg.Summary
	location *time.Location
	text     strings.Builder
}

func newSummaryView(summary *reg.Summary, location *time.Location) *summaryView {
	return &summaryView{summary: summary, location: location}
}

func (v *summaryView) String() string {
	v.text.Reset()
	period := v.summary.Period()
	v.line("%s, del %s al %s", v.summary.Zone(), v.time(period.From()), v.time(period.To()))
	v.moisture()
	v.gaps()
	v.waterings()
	v.skipped()
	v.temperature()
	v.rain()
	v.line("")
	return v.text.String()
}

func (v *summaryView) line(format string, args ...any) {
	fmt.Fprintf(&v.text, format+"\n", args...)
}

func (v *summaryView) time(at time.Time) string {
	return at.In(v.location).Format("02/01 15:04")
}

func (v *summaryView) moisture() {
	moistures := v.summary.Moistures()
	if len(moistures) == 0 {
		v.line("  Humitat: cap lectura vàlida")
		return
	}
	byPercent := func(a, b reg.Moisture) int { return cmp.Compare(a.Percent(), b.Percent()) }
	last := moistures[len(moistures)-1]
	lowest, highest := slices.MinFunc(moistures, byPercent), slices.MaxFunc(moistures, byPercent)
	v.line("  Humitat: %.0f %% (%s), mínim %.0f %% (%s), màxim %.0f %% (%s)",
		last.Percent(), v.time(last.At()), lowest.Percent(), v.time(lowest.At()), highest.Percent(), v.time(highest.At()))
}

func (v *summaryView) gaps() {
	for _, gap := range v.summary.Gaps() {
		v.line("  Sensor sense lectures vàlides: del %s al %s", v.time(gap.From()), v.time(gap.To()))
	}
}

func (v *summaryView) waterings() {
	if len(v.summary.Waterings()) == 0 {
		v.line("  Regs: cap")
	}
	for _, watering := range v.summary.Waterings() {
		v.line("  Reg: %s, %.0f s, humitat abans %s, %s",
			v.time(watering.At()), watering.Duration().Seconds(), percent(watering.MoistureBefore()), origin(watering.Prediction()))
	}
}

func origin(prediction *reg.Prediction) string {
	if prediction == nil {
		return "origen no registrat"
	}
	return fmt.Sprintf("decidit pel model (%s), després %s", prediction.Reason(), percent(prediction.MoistureAfter()))
}

func (v *summaryView) skipped() {
	times := make(map[string]int)
	var reasons []string
	for _, skipped := range v.summary.Skipped() {
		if times[skipped.Reason()] == 0 {
			reasons = append(reasons, skipped.Reason())
		}
		times[skipped.Reason()]++
	}
	for _, reason := range reasons {
		v.line("  Reg descartat: %s, %d vegades", reason, times[reason])
	}
}

func (v *summaryView) temperature() {
	var temperatures []float64
	for _, weather := range v.summary.Weather() {
		if temperature := weather.Temperature(); temperature != nil {
			temperatures = append(temperatures, *temperature)
		}
	}
	if len(temperatures) == 0 {
		v.line("  Temperatura: sense dades")
		return
	}
	v.line("  Temperatura: entre %.0f i %.0f °C", slices.Min(temperatures), slices.Max(temperatures))
}

func (v *summaryView) rain() {
	var rainy []time.Time
	for _, weather := range v.summary.Weather() {
		if raining := weather.Raining(); raining != nil && *raining {
			rainy = append(rainy, weather.At())
		}
	}
	if len(rainy) > 0 {
		v.line("  Pluja: primera detecció %s, darrera %s", v.time(rainy[0]), v.time(rainy[len(rainy)-1]))
	}
}

func percent(value *float64) string {
	if value == nil {
		return "desconeguda"
	}
	return fmt.Sprintf("%.0f %%", *value)
}
