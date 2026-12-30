package influxdb2

import (
	"context"
	"fmt"

	"github.com/influxdata/influxdb-client-go/v2/api/query"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type ForecastRepository struct {
	querier *Querier
}

func (f ForecastRepository) Find(ctx context.Context, period reg.Period) ([]reg.Forecast, error) {
	var forecast []reg.Forecast
	err := f.querier.each(ctx, period, pivotedMeasurement("forecast_v2"), func(record *query.FluxRecord) {
		forecast = append(forecast, reg.NewForecast(
			record.Time(), number(record, "temperature"), number(record, "relative_humidity"), number(record, "precipitation_probability"),
		))
	})
	if err != nil {
		return nil, fmt.Errorf("error querying forecast: %w", err)
	}
	return forecast, nil
}

func NewForecastRepository(querier *Querier) *ForecastRepository {
	return &ForecastRepository{querier: querier}
}
