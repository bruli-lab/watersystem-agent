package cli_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bruli-lab/go-core/cqs"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
	"github.com/bruli-lab/watersystem-agent/internal/infra/cli"
)

const expectedSummary = `Bonsai big, del 01/12 13:00 al 01/12 16:00
  Humitat: 100 % (01/12 13:15), mínim 40 % (01/12 13:00), màxim 100 % (01/12 13:15)
  Sensor sense lectures vàlides: del 01/12 13:30 al 01/12 16:00
  Reg: 01/12 13:00, 25 s, humitat abans desconeguda, decidit pel model (model), després 100 %
  Reg: 01/12 15:00, 20 s, humitat abans desconeguda, origen no registrat
  Reg descartat: raining, 2 vegades
  Temperatura: entre 8 i 12 °C
  Pluja: primera detecció 01/12 13:00, darrera 01/12 14:00

`

const expectedEmptySummary = `Bonsai big, del 01/12 13:00 al 01/12 16:00
  Humitat: cap lectura vàlida
  Sensor sense lectures vàlides: del 01/12 13:00 al 01/12 16:00
  Regs: cap
  Temperatura: sense dades

`

func TestCommand_Run(t *testing.T) {
	t.Parallel()
	errTest := errors.New("error")
	noon := fixtures.Noon()
	zone, period := fixtures.ZoneBuilder{}.Build(t), fixtures.PeriodBuilder{}.Build(t)
	later := noon.Add(15 * time.Minute)
	full := reg.NewSummary(zone, period, &reg.SummaryData{
		Moistures: reg.NewMoistures(zone, []reg.SensorReading{
			fixtures.SensorReadingBuilder{}.Build(), fixtures.SensorReadingBuilder{At: &later, Voltage: new(fixtures.V100)}.Build(),
		}),
		Waterings:   reg.Waterings{reg.NewWatering(noon, 25*time.Second), reg.NewWatering(noon.Add(2*time.Hour), 20*time.Second)},
		Predictions: []reg.Prediction{fixtures.PredictionBuilder{}.Build(t)},
		Skipped: []reg.SkippedWatering{
			reg.NewSkippedWatering(zone, noon, "raining", nil), reg.NewSkippedWatering(zone, later, "raining", nil),
		},
		Weather: []reg.Weather{
			reg.NewWeather(noon, new(8.0), nil, new(true)), reg.NewWeather(noon.Add(time.Hour), new(12.0), nil, new(true)),
			reg.NewWeather(noon.Add(2*time.Hour), nil, nil, nil),
		},
	})
	tests := []struct {
		name          string
		args          []string
		result        any
		handleErr     error
		expectedErr   error
		expectedOut   string
		expectedZones []string
	}{
		{name: "with zero hours, then it returns an error", args: []string{"-hores", "0"}, expectedErr: cli.ErrInvalidHours},
		{name: "and the query fails, then it returns same error", handleErr: errTest, expectedErr: errTest, expectedZones: []string{"a"}},
		{
			name: "and the result is unknown, then it returns an error", result: 1,
			expectedErr: cli.ErrUnexpectedResult, expectedZones: []string{"a"},
		},
		{
			name: "without arguments, then it prints every zone", result: full,
			expectedOut: expectedSummary + expectedSummary, expectedZones: []string{"a", "b"},
		},
		{
			name: "with a zone without data, then it prints only that zone", args: []string{"-zona", "b", "-hores", "3"},
			result: reg.NewSummary(zone, period, &reg.SummaryData{}), expectedOut: expectedEmptySummary, expectedZones: []string{"b"},
		},
	}
	for _, tt := range tests {
		t.Run(`Given a Command,
		when Run method is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			madrid, err := time.LoadLocation("Europe/Madrid")
			require.NoError(t, err)
			handler := &cqs.QueryHandlerMock{
				HandleFunc: func(context.Context, cqs.Query) (any, error) { return tt.result, tt.handleErr },
			}
			var out bytes.Buffer
			err = cli.New(handler, []string{"a", "b"}, madrid, fixtures.Noon, &out).Run(t.Context(), tt.args)
			require.ErrorIs(t, err, tt.expectedErr)
			require.Equal(t, tt.expectedOut, out.String())
			var zones []string
			for _, call := range handler.HandleCalls() {
				query, ok := call.Query.(app.FindZoneSummaryQuery)
				require.True(t, ok)
				require.Equal(t, noon, query.To)
				zones = append(zones, query.Zone)
			}
			require.Equal(t, tt.expectedZones, zones)
		})
	}
}
