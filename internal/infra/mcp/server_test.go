package mcp_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/bruli-lab/go-core/cqs"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
	"github.com/bruli-lab/watersystem-agent/internal/infra/mcp"
)

const (
	summaryTool  = "zone_summary"
	historyTool  = "soil_moisture_history"
	forecastTool = "weather_forecast"
)

func connect(t *testing.T, handler cqs.QueryHandler) *sdk.ClientSession {
	t.Helper()
	madrid, err := time.LoadLocation("Europe/Madrid")
	require.NoError(t, err)
	serverSide, clientSide := sdk.NewInMemoryTransports()
	server := mcp.NewServer(handler, []string{fixtures.ZoneName}, madrid, fixtures.Noon)
	serverSession, err := server.Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v1"}, nil)
	session, err := client.Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = session.Close()
		_ = serverSession.Wait()
	})
	return session
}

func answering(result any, err error) *cqs.QueryHandlerMock {
	return &cqs.QueryHandlerMock{HandleFunc: func(context.Context, cqs.Query) (any, error) { return result, err }}
}

func call(t *testing.T, handler cqs.QueryHandler, tool string, arguments map[string]any) (text string, failed bool) {
	t.Helper()
	result, err := connect(t, handler).CallTool(t.Context(), &sdk.CallToolParams{Name: tool, Arguments: arguments})
	require.NoError(t, err)
	require.NotEmpty(t, result.Content)
	content, ok := result.Content[0].(*sdk.TextContent)
	require.True(t, ok)
	return content.Text, result.IsError
}

func summary(t *testing.T) *reg.Summary {
	t.Helper()
	noon := fixtures.Noon()
	later := noon.Add(15 * time.Minute)
	zone := fixtures.ZoneBuilder{}.Build(t)
	return reg.NewSummary(zone, fixtures.PeriodBuilder{}.Build(t), &reg.SummaryData{
		Moistures: reg.NewMoistures(zone, []reg.SensorReading{
			fixtures.SensorReadingBuilder{}.Build(), fixtures.SensorReadingBuilder{At: &later, Voltage: new(fixtures.V100)}.Build(),
		}),
		Waterings:   reg.Waterings{reg.NewWatering(noon, 25*time.Second), reg.NewWatering(noon.Add(time.Hour), 20*time.Second)},
		Predictions: []reg.Prediction{fixtures.PredictionBuilder{}.Build(t)},
		Skipped: []reg.SkippedWatering{
			reg.NewSkippedWatering(zone, noon, "raining", nil), reg.NewSkippedWatering(zone, later, "raining", nil),
			reg.NewSkippedWatering(zone, later, "new_reason", nil),
		},
		Weather: []reg.Weather{
			reg.NewWeather(noon, new(8.0), nil, new(true)), reg.NewWeather(later, new(12.0), nil, new(true)),
			reg.NewWeather(noon.Add(time.Hour), nil, nil, nil),
		},
	})
}

func TestServer_ListTools(t *testing.T) {
	t.Parallel()
	t.Run(`Given a Server,
	when its tools are listed,
	then all of them are read only`, func(t *testing.T) {
		t.Parallel()
		result, err := connect(t, answering(nil, nil)).ListTools(t.Context(), nil)
		require.NoError(t, err)
		names := make([]string, 0, len(result.Tools))
		for _, tool := range result.Tools {
			names = append(names, tool.Name)
			require.True(t, tool.Annotations.ReadOnlyHint)
		}
		require.ElementsMatch(t, []string{"list_zones", summaryTool, historyTool, forecastTool}, names)
	})
}

func TestServer_Answers(t *testing.T) {
	t.Parallel()
	zone, period := fixtures.ZoneBuilder{}.Build(t), fixtures.PeriodBuilder{}.Build(t)
	noon := fixtures.Noon()
	zoneArgument := map[string]any{"zone": fixtures.ZoneName}
	soaked := reg.NewSummary(zone, period, &reg.SummaryData{
		Moistures: reg.NewMoistures(zone, []reg.SensorReading{fixtures.SensorReadingBuilder{Voltage: new(1.056)}.Build()}),
	})
	tests := []struct {
		name      string
		tool      string
		arguments map[string]any
		result    any
		expected  string
	}{
		{name: "list_zones, then it returns them", tool: "list_zones", expected: `{"zones":["Bonsai big"]}`},
		{
			name: "zone_summary, then it returns every fact in local time", tool: summaryTool, arguments: zoneArgument, result: summary(t),
			expected: `{
				"zone":"Bonsai big",
				"period":{"from":"2026-12-01T13:00:00+01:00","to":"2026-12-01T16:00:00+01:00"},
				"warnings":[],
				"soilMoisture":{
					"last":{"at":"2026-12-01T13:15:00+01:00","percent":100},
					"lowest":{"at":"2026-12-01T13:00:00+01:00","percent":40},
					"highest":{"at":"2026-12-01T13:15:00+01:00","percent":100}},
				"withoutReadings":[{"from":"2026-12-01T13:30:00+01:00","to":"2026-12-01T16:00:00+01:00"}],
				"waterings":[
					{"at":"2026-12-01T13:00:00+01:00","seconds":25,"origin":"model","prediction":{
						"at":"2026-12-01T13:00:00+01:00","reason":"model","seconds":25,"executed":true,
						"moistureBeforePercent":40,"moistureAfterPercent":100,"reachedTarget":true}},
					{"at":"2026-12-01T14:00:00+01:00","seconds":20,"moistureBeforePercent":100,"origin":"unknown"}],
				"skipped":[
					{"reason":"raining","meaning":"The rain sensor detected rain","times":2,
						"first":"2026-12-01T13:00:00+01:00","last":"2026-12-01T13:15:00+01:00"},
					{"reason":"new_reason","times":1,"first":"2026-12-01T13:15:00+01:00","last":"2026-12-01T13:15:00+01:00"}],
				"predictions":[{
					"at":"2026-12-01T13:00:00+01:00","reason":"model","seconds":25,"executed":true,
					"moistureBeforePercent":40,"moistureAfterPercent":100,"reachedTarget":true}],
				"cabinetTemperatureCelsius":{"lowest":8,"highest":12},
				"rainDetected":{"first":"2026-12-01T13:00:00+01:00","last":"2026-12-01T13:15:00+01:00"}}`,
		},
		{
			name: "zone_summary without data, then it warns", tool: summaryTool, arguments: zoneArgument,
			result: reg.NewSummary(zone, period, &reg.SummaryData{}),
			expected: `{
				"zone":"Bonsai big",
				"period":{"from":"2026-12-01T13:00:00+01:00","to":"2026-12-01T16:00:00+01:00"},
				"warnings":["There are no valid soil moisture readings in this period.","There are no weather data in this period."],
				"withoutReadings":[{"from":"2026-12-01T13:00:00+01:00","to":"2026-12-01T16:00:00+01:00"}],
				"waterings":[],"skipped":[],"predictions":[]}`,
		},
		{
			name: "soil_moisture_history with a sensor over 100 %, then it warns",
			tool: historyTool, arguments: zoneArgument, result: soaked,
			expected: `{
				"zone":"Bonsai big",
				"period":{"from":"2026-12-01T13:00:00+01:00","to":"2026-12-01T16:00:00+01:00"},
				"warnings":["Every reading is over 100 %. The sensor or its calibration may be wrong, so do not trust the moisture. ` +
				`While it reads over 60 %, the system does not water this zone on its own."],
				"readings":[{"at":"2026-12-01T13:00:00+01:00","percent":185.1}],
				"withoutReadings":[{"from":"2026-12-01T13:15:00+01:00","to":"2026-12-01T16:00:00+01:00"}]}`,
		},
		{
			name: "weather_forecast, then it returns every hour", tool: forecastTool,
			result: []reg.Forecast{reg.NewForecast(noon, new(10.04), new(70.0), nil)},
			expected: `{"warnings":[],"hours":[
				{"at":"2026-12-01T13:00:00+01:00","temperatureCelsius":10,"humidityPercent":70}]}`,
		},
		{
			name: "weather_forecast without data, then it warns", tool: forecastTool, result: []reg.Forecast(nil),
			expected: `{"warnings":["There is no forecast stored for these hours."],"hours":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(`Given a Server,
		when a client calls `+tt.name, func(t *testing.T) {
			t.Parallel()
			text, failed := call(t, answering(tt.result, nil), tt.tool, tt.arguments)
			require.False(t, failed, text)
			require.True(t, json.Valid([]byte(text)))
			require.JSONEq(t, tt.expected, text)
		})
	}
}

func TestServer_Errors(t *testing.T) {
	t.Parallel()
	valid := map[string]any{"zone": fixtures.ZoneName}
	with := func(from, to string) map[string]any {
		return map[string]any{"zone": fixtures.ZoneName, "from": from, "to": to}
	}
	tests := []struct {
		name      string
		tool      string
		arguments map[string]any
		result    any
		err       error
		expected  string
	}{
		{name: "an unknown zone", tool: summaryTool, arguments: map[string]any{"zone": "Foo"}, expected: "the zones are: Bonsai big"},
		{name: "an invalid start", tool: summaryTool, arguments: with("yesterday", ""), expected: "invalid time"},
		{name: "an invalid end", tool: summaryTool, arguments: with("", "now"), expected: "invalid time"},
		{
			name: "a summary that is too long", tool: summaryTool,
			arguments: with("2026-10-01T00:00", "2026-12-01T00:00"), expected: "the maximum is 31 days",
		},
		{
			name: "a history that is too long", tool: historyTool,
			arguments: with("2026-11-01T00:00", "2026-11-05T00:00"), expected: "the maximum is 3 days",
		},
		{name: "too many forecast hours", tool: forecastTool, arguments: map[string]any{"hours": 49}, expected: "between 1 and 48"},
		{name: "a failing summary", tool: summaryTool, arguments: valid, err: errors.New("database down"), expected: "database down"},
		{name: "a failing history", tool: historyTool, arguments: valid, err: errors.New("database down"), expected: "database down"},
		{name: "a failing forecast", tool: forecastTool, err: errors.New("database down"), expected: "database down"},
		{name: "an unexpected result", tool: summaryTool, arguments: valid, result: 1, expected: "unexpected query result"},
	}
	for _, tt := range tests {
		t.Run(`Given a Server,
		when a client asks for `+tt.name+`,
		then the tool returns an error that explains it`, func(t *testing.T) {
			t.Parallel()
			text, failed := call(t, answering(tt.result, tt.err), tt.tool, tt.arguments)
			require.True(t, failed)
			require.Contains(t, text, tt.expected)
		})
	}
}

func TestServer_Period(t *testing.T) {
	t.Parallel()
	noon := fixtures.Noon()
	tests := []struct {
		name                     string
		arguments                map[string]any
		expectedFrom, expectedTo time.Time
	}{
		{name: "without times, then it asks for the last 24 hours", expectedFrom: noon.Add(-24 * time.Hour), expectedTo: noon},
		{
			name:         "with local times, then it uses the local time zone",
			arguments:    map[string]any{"from": "2026-07-01T08:00", "to": "2026-07-01T10:00"},
			expectedFrom: time.Date(2026, time.July, 1, 6, 0, 0, 0, time.UTC),
			expectedTo:   time.Date(2026, time.July, 1, 8, 0, 0, 0, time.UTC),
		},
		{
			name:         "with a time zone, then it respects it",
			arguments:    map[string]any{"from": "2026-12-01T08:00:00Z"},
			expectedFrom: time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC), expectedTo: noon,
		},
	}
	for _, tt := range tests {
		t.Run(`Given a Server,
		when a client calls zone_summary `+tt.name, func(t *testing.T) {
			t.Parallel()
			handler := answering(summary(t), nil)
			arguments := map[string]any{"zone": fixtures.ZoneName}
			maps.Copy(arguments, tt.arguments)
			_, failed := call(t, handler, summaryTool, arguments)
			require.False(t, failed)
			query, ok := handler.HandleCalls()[0].Query.(app.FindZoneSummaryQuery)
			require.True(t, ok)
			require.True(t, tt.expectedFrom.Equal(query.From), query.From)
			require.True(t, tt.expectedTo.Equal(query.To), query.To)
		})
	}
}
