package mcp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const (
	day                  = 24 * time.Hour
	maxSummaryPeriod     = 31 * day
	maxHistoryPeriod     = 3 * day
	defaultForecastHours = 24
	maxForecastHours     = 48
	localTimeLayout      = "2006-01-02T15:04"
)

var (
	ErrUnexpectedResult     = errors.New("unexpected query result")
	ErrUnknownZone          = errors.New("unknown zone")
	ErrInvalidTime          = errors.New("invalid time, use 2026-12-30T08:45 in local time")
	ErrPeriodTooLong        = errors.New("the period is too long")
	ErrInvalidForecastHours = fmt.Errorf("hours must be between 1 and %d", maxForecastHours)
)

type noInput struct{}

type zonesOutput struct {
	Zones []string `json:"zones"`
}

type periodInput struct {
	Zone string `json:"zone" jsonschema:"zone name, as list_zones returns it"`
	From string `json:"from,omitempty" jsonschema:"start in local time, such as 2026-12-30T08:45. By default, 24 hours before the end"`
	To   string `json:"to,omitempty" jsonschema:"end in local time, such as 2026-12-30T20:00. By default, now"`
}

type forecastInput struct {
	Hours int `json:"hours,omitempty" jsonschema:"how many hours ahead, 24 by default and 48 at most"`
}

func (t tools) listZones(context.Context, *sdk.CallToolRequest, noInput) (*sdk.CallToolResult, zonesOutput, error) {
	return nil, zonesOutput{Zones: t.zones}, nil
}

func (t tools) zoneSummary(
	ctx context.Context, _ *sdk.CallToolRequest, input periodInput,
) (*sdk.CallToolResult, *summaryOutput, error) {
	summary, err := t.findSummary(ctx, input, maxSummaryPeriod)
	if err != nil {
		return nil, nil, err
	}
	return nil, t.newSummaryOutput(summary), nil
}

func (t tools) soilMoistureHistory(
	ctx context.Context, _ *sdk.CallToolRequest, input periodInput,
) (*sdk.CallToolResult, *historyOutput, error) {
	summary, err := t.findSummary(ctx, input, maxHistoryPeriod)
	if err != nil {
		return nil, nil, err
	}
	return nil, t.newHistoryOutput(summary), nil
}

func (t tools) weatherForecast(
	ctx context.Context, _ *sdk.CallToolRequest, input forecastInput,
) (*sdk.CallToolResult, *forecastOutput, error) {
	hours := input.Hours
	if hours == 0 {
		hours = defaultForecastHours
	}
	if hours < 0 || hours > maxForecastHours {
		return nil, nil, ErrInvalidForecastHours
	}
	from := t.now().Truncate(time.Hour)
	query := app.FindForecastQuery{From: from, To: from.Add(time.Duration(hours) * time.Hour)}
	forecast, err := ask[[]reg.Forecast](ctx, t, query)
	if err != nil {
		return nil, nil, err
	}
	return nil, t.newForecastOutput(forecast), nil
}

func (t tools) findSummary(ctx context.Context, input periodInput, longest time.Duration) (*reg.Summary, error) {
	if !slices.Contains(t.zones, input.Zone) {
		return nil, fmt.Errorf("%w %q, the zones are: %s", ErrUnknownZone, input.Zone, strings.Join(t.zones, ", "))
	}
	to, err := t.parseTime(input.To, t.now())
	if err != nil {
		return nil, err
	}
	from, err := t.parseTime(input.From, to.Add(-day))
	if err != nil {
		return nil, err
	}
	if to.Sub(from) > longest {
		return nil, fmt.Errorf("%w, the maximum is %.0f days", ErrPeriodTooLong, longest.Hours()/day.Hours())
	}
	return ask[*reg.Summary](ctx, t, app.FindZoneSummaryQuery{Zone: input.Zone, From: from, To: to})
}

func (t tools) parseTime(value string, byDefault time.Time) (time.Time, error) {
	if value == "" {
		return byDefault, nil
	}
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at, nil
	}
	at, err := time.ParseInLocation(localTimeLayout, value, t.location)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", ErrInvalidTime, value)
	}
	return at, nil
}
