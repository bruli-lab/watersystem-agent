package ntfy

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const (
	hourLayout = "15:04"

	titleNormal    = "Saó: tot normal"
	titleAttention = "Saó: hi ha avisos"
)

var alertTexts = map[reg.Alert]string{
	reg.AlertNoReadings:         "El sensor no ha donat cap lectura vàlida.",
	reg.AlertGaps:               "El sensor ha estat estones sense lectures vàlides",
	reg.AlertOverSaturation:     "El sensor marca sempre més del 100 %: no te'n fiïs. Mentrestant, el sistema no regarà per sequedat.",
	reg.AlertDry:                "La terra està per sota del 40 %.",
	reg.AlertSuspiciousReadings: "El sistema ha descartat regs perquè la lectura del sensor no era creïble.",
	reg.AlertModelError:         "El model d'assecat ha fallat alguna vegada.",
}

func newMessage(topic string, report *reg.Report, location *time.Location) message {
	title, tag := titleNormal, "seedling"
	if report.NeedsAttention() {
		title, tag = titleAttention, "warning"
	}
	sections := make([]string, 0, len(report.UnreadZones())+len(report.Summaries())+1)
	for _, zone := range report.UnreadZones() {
		sections = append(sections, zone+"\n⚠ No he pogut llegir les dades.")
	}
	for _, summary := range report.Summaries() {
		sections = append(sections, zoneText(summary, location))
	}
	sections = append(sections, rainText(report.Summaries(), location)+forecastText(report.Forecast()))
	return message{Topic: topic, Title: title, Message: strings.Join(sections, "\n\n"), Tags: []string{tag}}
}

func zoneText(summary *reg.Summary, location *time.Location) string {
	lines := []string{summary.Zone()}
	if moistures := summary.Moistures(); len(moistures) > 0 {
		lowest, highest := math.Inf(1), math.Inf(-1)
		for _, moisture := range moistures {
			lowest, highest = min(lowest, moisture.Percent()), max(highest, moisture.Percent())
		}
		lines = append(lines, fmt.Sprintf("Humitat: %.0f %% (entre %.0f i %.0f)", moistures[len(moistures)-1].Percent(), lowest, highest))
	}
	if len(summary.Waterings()) == 0 {
		lines = append(lines, "Sense regs")
	}
	for _, watering := range summary.Waterings() {
		origin := "origen no registrat"
		if watering.Prediction() != nil {
			origin = "decidit pel model"
		}
		lines = append(lines, fmt.Sprintf("Reg: %s, %.0f s, %s", hour(watering.At(), location), watering.Duration().Seconds(), origin))
	}
	for _, alert := range summary.Alerts() {
		text := alertTexts[alert]
		if alert == reg.AlertGaps {
			text += gapsText(summary.Gaps(), location)
		}
		lines = append(lines, "⚠ "+text)
	}
	return strings.Join(lines, "\n")
}

func gapsText(gaps []reg.Period, location *time.Location) string {
	texts := make([]string, len(gaps))
	for i, gap := range gaps {
		texts[i] = hour(gap.From(), location) + "–" + hour(gap.To(), location)
	}
	return ": " + strings.Join(texts, ", ") + "."
}

func rainText(summaries []*reg.Summary, location *time.Location) string {
	if len(summaries) == 0 {
		return ""
	}
	for _, weather := range summaries[0].Weather() {
		if weather.Raining() != nil && *weather.Raining() {
			return fmt.Sprintf("Ha plogut (primera detecció a les %s)\n", hour(weather.At(), location))
		}
	}
	return ""
}

func forecastText(forecast []reg.Forecast) string {
	lowest, highest, rain := math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, f := range forecast {
		if f.Temperature() != nil {
			lowest, highest = min(lowest, *f.Temperature()), max(highest, *f.Temperature())
		}
		if f.RainProbability() != nil {
			rain = max(rain, *f.RainProbability())
		}
	}
	var parts []string
	if !math.IsInf(lowest, 1) {
		parts = append(parts, fmt.Sprintf("entre %.0f i %.0f °C", lowest, highest))
	}
	if !math.IsInf(rain, -1) {
		parts = append(parts, fmt.Sprintf("pluja fins al %.0f %%", rain))
	}
	if len(parts) == 0 {
		return "Previsió: no hi ha dades"
	}
	return "Previsió per a 24 h: " + strings.Join(parts, ", ")
}

func hour(at time.Time, location *time.Location) string {
	return at.In(location).Format(hourLayout)
}
