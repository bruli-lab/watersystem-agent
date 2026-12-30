//go:build functional

package functional_test

import (
	"encoding/json"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/demo"
)

func call(t *testing.T, influxToken, tool string, arguments map[string]any) *sdk.CallToolResult {
	t.Helper()
	client := sdk.NewClient(&sdk.Implementation{Name: "functional", Version: "v1"}, nil)
	session, err := client.Connect(t.Context(), &sdk.CommandTransport{Command: command(t.Context(), "mcp", influxToken)}, nil)
	require.NoError(t, err)
	defer func() { require.NoError(t, session.Close()) }()
	result, err := session.CallTool(t.Context(), &sdk.CallToolParams{Name: tool, Arguments: arguments})
	require.NoError(t, err)
	return result
}

func decode(t *testing.T, result *sdk.CallToolResult, target any) {
	t.Helper()
	content, ok := result.Content[0].(*sdk.TextContent)
	require.True(t, ok)
	require.False(t, result.IsError, content.Text)
	require.NoError(t, json.Unmarshal([]byte(content.Text), target))
}

func TestMCP(t *testing.T) {
	t.Run(`Given a zone watered by the model,
	when a client asks for its summary,
	then it returns the watering and its origin`, func(t *testing.T) {
		var summary struct {
			Waterings []struct {
				Origin  string
				Seconds float64
			}
			Skipped []struct{ Reason, Meaning string }
		}
		decode(t, call(t, readOnlyToken, "zone_summary", map[string]any{"zone": demo.BigZone}), &summary)
		require.Len(t, summary.Waterings, 1)
		require.Equal(t, "model", summary.Waterings[0].Origin)
		require.InDelta(t, 27, summary.Waterings[0].Seconds, 0)
		require.Len(t, summary.Skipped, 2)
		require.NotEmpty(t, summary.Skipped[0].Meaning)
	})
	t.Run(`Given a day of readings,
	when a client asks for the moisture history,
	then it returns them and the silence of the sensor`, func(t *testing.T) {
		var history struct{ Readings, WithoutReadings []any }
		decode(t, call(t, readOnlyToken, "soil_moisture_history", map[string]any{"zone": demo.SmallZone}), &history)
		require.Greater(t, len(history.Readings), 80)
		require.Len(t, history.WithoutReadings, 1)
	})
	t.Run(`Given a stored forecast,
	when a client asks for the next 6 hours,
	then it returns 6 hours`, func(t *testing.T) {
		var forecast struct{ Hours []any }
		decode(t, call(t, readOnlyToken, "weather_forecast", map[string]any{"hours": 6}), &forecast)
		require.Len(t, forecast.Hours, 6)
	})
	t.Run(`Given a wrong token,
	when a client asks for a summary,
	then the tool returns an error instead of an empty answer`, func(t *testing.T) {
		require.True(t, call(t, "wrong", "zone_summary", map[string]any{"zone": demo.BigZone}).IsError)
	})
}
