package ntfy_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
	"github.com/bruli-lab/watersystem-agent/internal/infra/ntfy"
)

const (
	user     = "user"
	password = "password"
)

type received struct {
	Topic, Title, Message string
	Tags                  []string
}

func report(t *testing.T) *reg.Report {
	t.Helper()
	noon := fixtures.Noon()
	zone, period := fixtures.ZoneBuilder{}.Build(t), fixtures.PeriodBuilder{}.Build(t)
	watered := reg.NewSummary(zone, period, &reg.SummaryData{
		Moistures:   reg.NewMoistures(zone, []reg.SensorReading{fixtures.SensorReadingBuilder{Voltage: new(1.056)}.Build()}),
		Waterings:   reg.Waterings{reg.NewWatering(noon, 25*time.Second), reg.NewWatering(noon.Add(time.Hour), 20*time.Second)},
		Predictions: []reg.Prediction{fixtures.PredictionBuilder{}.Build(t)},
		Weather:     []reg.Weather{reg.NewWeather(noon, nil, nil, new(false)), reg.NewWeather(noon.Add(time.Hour), nil, nil, new(true))},
	})
	silent := reg.NewSummary(zone, period, &reg.SummaryData{})
	forecast := []reg.Forecast{
		reg.NewForecast(noon, new(4.2), nil, new(5.0)), reg.NewForecast(noon.Add(time.Hour), new(11.6), nil, new(30.0)),
	}
	return reg.NewReport([]*reg.Summary{watered, silent}, []string{"Bonsai small"}, forecast)
}

func normalReport(t *testing.T) *reg.Report {
	t.Helper()
	var readings []reg.SensorReading
	for at := fixtures.Noon(); at.Before(fixtures.Noon().Add(3 * time.Hour)); at = at.Add(reg.ReadingWindow) {
		readings = append(readings, fixtures.SensorReadingBuilder{At: &at, Voltage: new(1.386)}.Build())
	}
	zone := fixtures.ZoneBuilder{}.Build(t)
	summary := reg.NewSummary(zone, fixtures.PeriodBuilder{}.Build(t), &reg.SummaryData{Moistures: reg.NewMoistures(zone, readings)})
	return reg.NewReport([]*reg.Summary{summary}, nil, nil)
}

func TestPublisher_Publish(t *testing.T) {
	t.Parallel()
	madrid, err := time.LoadLocation("Europe/Madrid")
	require.NoError(t, err)
	tests := []struct {
		name     string
		report   *reg.Report
		expected received
	}{
		{
			name: "with alerts, then it sends every fact in local time", report: report(t),
			expected: received{Topic: "topic", Title: "Saó: hi ha avisos", Tags: []string{"warning"}, Message: `Bonsai small
⚠ No he pogut llegir les dades.

Bonsai big
Humitat: 185 % (entre 185 i 185)
Reg: 13:00, 25 s, decidit pel model
Reg: 14:00, 20 s, origen no registrat
⚠ El sensor ha estat estones sense lectures vàlides: 13:15–16:00.
⚠ El sensor marca sempre més del 100 %: no te'n fiïs. Mentrestant, el sistema no regarà per sequedat.

Bonsai big
Sense regs
⚠ El sensor no ha donat cap lectura vàlida.

Ha plogut (primera detecció a les 14:00)
Previsió per a 24 h: entre 4 i 12 °C, pluja fins al 30 %`},
		},
		{
			name: "without alerts, then it says that everything is normal", report: normalReport(t),
			expected: received{Topic: "topic", Title: "Saó: tot normal", Tags: []string{"seedling"}, Message: `Bonsai big
Humitat: 70 % (entre 70 i 70)
Sense regs

Previsió: no hi ha dades`},
		},
	}
	for _, tt := range tests {
		t.Run(`Given a Publisher,
		when Publish is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			var sent received
			server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				gotUser, gotPassword, _ := r.BasicAuth()
				assert.Equal(t, user, gotUser)
				assert.Equal(t, password, gotPassword)
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
			}))
			defer server.Close()
			require.NoError(t, ntfy.NewPublisher(server.URL, "topic", user, password, madrid).Publish(t.Context(), tt.report))
			require.Equal(t, tt.expected, sent)
		})
	}
	t.Run(`Given a Publisher with wrong credentials,
	when Publish is called,
	then it returns an error with the status`, func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}))
		defer server.Close()
		err := ntfy.NewPublisher(server.URL, "topic", user, password, madrid).Publish(t.Context(), normalReport(t))
		require.ErrorContains(t, err, "403")
	})
	for name, url := range map[string]string{"that does not answer": "http://127.0.0.1:1", "that is not valid": "://"} {
		t.Run(`Given a Publisher with a URL `+name+`,
		when Publish is called,
		then it returns an error`, func(t *testing.T) {
			t.Parallel()
			require.Error(t, ntfy.NewPublisher(url, "topic", user, password, madrid).Publish(t.Context(), normalReport(t)))
		})
	}
}
