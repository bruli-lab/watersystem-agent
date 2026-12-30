package influxdb2

import (
	"context"
	"fmt"

	"github.com/influxdata/influxdb-client-go/v2/api/query"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type WeatherRepository struct {
	querier *Querier
}

func (w WeatherRepository) Find(ctx context.Context, period reg.Period) ([]reg.Weather, error) {
	var weather []reg.Weather
	err := w.querier.each(ctx, period, pivotedMeasurement("weather"), func(record *query.FluxRecord) {
		weather = append(weather, reg.NewWeather(
			record.Time(), number(record, "temperature"), number(record, "humidity"), boolean(record, "is_raining"),
		))
	})
	if err != nil {
		return nil, fmt.Errorf("error querying weather: %w", err)
	}
	return weather, nil
}

func NewWeatherRepository(querier *Querier) *WeatherRepository {
	return &WeatherRepository{querier: querier}
}
