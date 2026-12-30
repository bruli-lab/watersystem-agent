package mcp

import (
	"context"
	"time"

	"github.com/bruli-lab/go-core/cqs"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	name         = "watersystem-agent"
	version      = "v1"
	queryTimeout = time.Minute
	instructions = `Read-only access to the irrigation data of a bonsai collection. Nothing here can water.
Answer only with what the tools return. If data are missing or a warning says that a sensor is not credible, say so.
Every 15 minutes the system evaluates each zone. Below 40 % it waters, above 60 % it does not, and in between a model decides.
The controller also has its own scheduled programs. Only the waterings decided by the model are recorded with their origin.
For any other watering the origin is unknown: it can be scheduled, manual, with fertilizer, by low moisture or a safety one.
A percentage over 100 is possible: it means wetter than the calibration reference.
Times are local to the bonsais.`
)

type tools struct {
	queries  cqs.QueryHandler
	zones    []string
	location *time.Location
	now      func() time.Time
}

func NewServer(queries cqs.QueryHandler, zones []string, location *time.Location, now func() time.Time) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: name, Version: version}, &sdk.ServerOptions{Instructions: instructions})
	t := tools{queries: queries, zones: zones, location: location, now: now}
	sdk.AddTool(server, readOnlyTool("list_zones", "List the names of the bonsai zones."), t.listZones)
	sdk.AddTool(server, readOnlyTool("zone_summary",
		"What happened in a zone: soil moisture, periods without readings, waterings and why others were skipped, "+
			"model predictions, temperature and rain. Use it first to explain a watering."), t.zoneSummary)
	sdk.AddTool(server, readOnlyTool("soil_moisture_history",
		"Soil moisture of a zone every 15 minutes, for at most 3 days. Use it to see how fast it dries."), t.soilMoistureHistory)
	sdk.AddTool(server, readOnlyTool("weather_forecast",
		"Hourly weather forecast from now on: temperature, humidity and rain probability."), t.weatherForecast)
	return server
}

func readOnlyTool(toolName, description string) *sdk.Tool {
	return &sdk.Tool{
		Name:        toolName,
		Description: description,
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)},
	}
}

func ask[Result any](ctx context.Context, t tools, query cqs.Query) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	var empty Result
	answer, err := t.queries.Handle(ctx, query)
	if err != nil {
		return empty, err
	}
	result, ok := answer.(Result)
	if !ok {
		return empty, ErrUnexpectedResult
	}
	return result, nil
}
