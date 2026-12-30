package mcp

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const (
	originModel   = "model"
	originUnknown = "unknown"

	warningNoReadings     = "There are no valid soil moisture readings in this period."
	warningOverSaturation = "Every reading is over 100 %. The sensor or its calibration may be wrong, so do not trust the moisture. " +
		"While it reads over 60 %, the system does not water this zone on its own."
	warningNoWeather  = "There are no weather data in this period."
	warningNoForecast = "There is no forecast stored for these hours."
)

type moistureOutput struct {
	At      string  `json:"at"`
	Percent float64 `json:"percent"`
}

type moistureStatsOutput struct {
	Last    moistureOutput `json:"last"`
	Lowest  moistureOutput `json:"lowest"`
	Highest moistureOutput `json:"highest"`
}

type periodOutput struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type predictionOutput struct {
	At                    string   `json:"at"`
	Reason                string   `json:"reason"`
	Seconds               float64  `json:"seconds"`
	Executed              bool     `json:"executed"`
	MoistureBeforePercent *float64 `json:"moistureBeforePercent,omitempty"`
	MoistureAfterPercent  *float64 `json:"moistureAfterPercent,omitempty"`
	ReachedTarget         *bool    `json:"reachedTarget,omitempty"`
}

type wateringOutput struct {
	At                    string            `json:"at"`
	Seconds               float64           `json:"seconds"`
	MoistureBeforePercent *float64          `json:"moistureBeforePercent,omitempty"`
	Origin                string            `json:"origin" jsonschema:"model, or unknown when the origin was not recorded"`
	Prediction            *predictionOutput `json:"prediction,omitempty"`
}

type skippedOutput struct {
	Reason  string `json:"reason"`
	Meaning string `json:"meaning,omitempty"`
	Times   int    `json:"times"`
	First   string `json:"first"`
	Last    string `json:"last"`
}

type rainOutput struct {
	First string `json:"first"`
	Last  string `json:"last"`
}

type temperatureOutput struct {
	Lowest  float64 `json:"lowest"`
	Highest float64 `json:"highest"`
}

type summaryOutput struct {
	Zone            string               `json:"zone"`
	Period          periodOutput         `json:"period"`
	Warnings        []string             `json:"warnings"`
	SoilMoisture    *moistureStatsOutput `json:"soilMoisture,omitempty"`
	WithoutReadings []periodOutput       `json:"withoutReadings"`
	Waterings       []wateringOutput     `json:"waterings"`
	Skipped         []skippedOutput      `json:"skipped"`
	Predictions     []predictionOutput   `json:"predictions"`
	Temperature     *temperatureOutput   `json:"cabinetTemperatureCelsius,omitempty"`
	Rain            *rainOutput          `json:"rainDetected,omitempty"`
}

type historyOutput struct {
	Zone            string           `json:"zone"`
	Period          periodOutput     `json:"period"`
	Warnings        []string         `json:"warnings"`
	Readings        []moistureOutput `json:"readings"`
	WithoutReadings []periodOutput   `json:"withoutReadings"`
}

type forecastHourOutput struct {
	At                     string   `json:"at"`
	TemperatureCelsius     *float64 `json:"temperatureCelsius,omitempty"`
	HumidityPercent        *float64 `json:"humidityPercent,omitempty"`
	RainProbabilityPercent *float64 `json:"rainProbabilityPercent,omitempty"`
}

type forecastOutput struct {
	Warnings []string             `json:"warnings"`
	Hours    []forecastHourOutput `json:"hours"`
}

func (t tools) newSummaryOutput(summary *reg.Summary) *summaryOutput {
	warnings := moistureWarnings(summary.Moistures())
	if len(summary.Weather()) == 0 {
		warnings = append(warnings, warningNoWeather)
	}
	return &summaryOutput{
		Zone:            summary.Zone(),
		Period:          t.period(summary.Period()),
		Warnings:        warnings,
		SoilMoisture:    t.moistureStats(summary.Moistures()),
		WithoutReadings: mapped(summary.Gaps(), t.period),
		Waterings:       mapped(summary.Waterings(), t.watering),
		Skipped:         t.skipped(summary.Skipped()),
		Predictions:     mapped(summary.Predictions(), t.prediction),
		Temperature:     temperature(summary.Weather()),
		Rain:            t.rain(summary.Weather()),
	}
}

func (t tools) newHistoryOutput(summary *reg.Summary) *historyOutput {
	return &historyOutput{
		Zone:            summary.Zone(),
		Period:          t.period(summary.Period()),
		Warnings:        moistureWarnings(summary.Moistures()),
		Readings:        mapped(summary.Moistures(), t.moisture),
		WithoutReadings: mapped(summary.Gaps(), t.period),
	}
}

func (t tools) newForecastOutput(forecast []reg.Forecast) *forecastOutput {
	warnings := []string{}
	if len(forecast) == 0 {
		warnings = append(warnings, warningNoForecast)
	}
	return &forecastOutput{Warnings: warnings, Hours: mapped(forecast, func(f reg.Forecast) forecastHourOutput {
		return forecastHourOutput{
			At:                     t.time(f.At()),
			TemperatureCelsius:     rounded(f.Temperature()),
			HumidityPercent:        rounded(f.Humidity()),
			RainProbabilityPercent: rounded(f.RainProbability()),
		}
	})}
}

func moistureWarnings(moistures reg.Moistures) []string {
	switch {
	case len(moistures) == 0:
		return []string{warningNoReadings}
	case moistures.AlwaysOverSaturation():
		return []string{warningOverSaturation}
	default:
		return []string{}
	}
}

func (t tools) time(at time.Time) string {
	return at.In(t.location).Format(time.RFC3339)
}

func (t tools) period(period reg.Period) periodOutput {
	return periodOutput{From: t.time(period.From()), To: t.time(period.To())}
}

func (t tools) moisture(moisture reg.Moisture) moistureOutput {
	return moistureOutput{At: t.time(moisture.At()), Percent: round(moisture.Percent())}
}

func (t tools) moistureStats(moistures reg.Moistures) *moistureStatsOutput {
	if len(moistures) == 0 {
		return nil
	}
	byPercent := func(a, b reg.Moisture) int { return cmp.Compare(a.Percent(), b.Percent()) }
	return &moistureStatsOutput{
		Last:    t.moisture(moistures[len(moistures)-1]),
		Lowest:  t.moisture(slices.MinFunc(moistures, byPercent)),
		Highest: t.moisture(slices.MaxFunc(moistures, byPercent)),
	}
}

func (t tools) watering(watering reg.Watering) wateringOutput {
	output := wateringOutput{
		At:                    t.time(watering.At()),
		Seconds:               watering.Duration().Seconds(),
		MoistureBeforePercent: rounded(watering.MoistureBefore()),
		Origin:                originUnknown,
	}
	if prediction := watering.Prediction(); prediction != nil {
		output.Origin = originModel
		output.Prediction = new(t.prediction(*prediction))
	}
	return output
}

func (t tools) prediction(prediction reg.Prediction) predictionOutput {
	return predictionOutput{
		At:                    t.time(prediction.At()),
		Reason:                prediction.Reason(),
		Seconds:               round(prediction.Duration().Seconds()),
		Executed:              prediction.Executed(),
		MoistureBeforePercent: rounded(prediction.MoistureBefore()),
		MoistureAfterPercent:  rounded(prediction.MoistureAfter()),
		ReachedTarget:         prediction.ReachedTarget(),
	}
}

func (t tools) skipped(skipped []reg.SkippedWatering) []skippedOutput {
	outputs := []skippedOutput{}
	for _, s := range skipped {
		at := t.time(s.At())
		i := slices.IndexFunc(outputs, func(o skippedOutput) bool { return o.Reason == s.Reason() })
		if i < 0 {
			outputs = append(outputs, skippedOutput{Reason: s.Reason(), Meaning: s.Meaning(), Times: 1, First: at, Last: at})
			continue
		}
		outputs[i].Times++
		outputs[i].Last = at
	}
	return outputs
}

func temperature(weather []reg.Weather) *temperatureOutput {
	var temperatures []float64
	for _, w := range weather {
		if w.Temperature() != nil {
			temperatures = append(temperatures, round(*w.Temperature()))
		}
	}
	if len(temperatures) == 0 {
		return nil
	}
	return &temperatureOutput{Lowest: slices.Min(temperatures), Highest: slices.Max(temperatures)}
}

func (t tools) rain(weather []reg.Weather) *rainOutput {
	var rain *rainOutput
	for _, w := range weather {
		if w.Raining() == nil || !*w.Raining() {
			continue
		}
		if rain == nil {
			rain = &rainOutput{First: t.time(w.At())}
		}
		rain.Last = t.time(w.At())
	}
	return rain
}

func mapped[S ~[]In, In, Out any](items S, convert func(In) Out) []Out {
	outputs := make([]Out, len(items))
	for i, item := range items {
		outputs[i] = convert(item)
	}
	return outputs
}

func round(value float64) float64 {
	return math.Round(value*10) / 10
}

func rounded(value *float64) *float64 {
	if value == nil {
		return nil
	}
	return new(round(*value))
}
