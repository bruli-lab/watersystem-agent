package influxdb2

import (
	"context"
	"fmt"

	"github.com/influxdata/influxdb-client-go/v2/api/query"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type SensorReadingRepository struct {
	querier *Querier
}

func (s SensorReadingRepository) FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) ([]reg.SensorReading, error) {
	pipeline := fmt.Sprintf(`  |> filter(fn: (r) => contains(set: %s, value: r._measurement) and r._field == "value")
  |> filter(fn: (r) => r._value >= %g and r._value <= %g)
  |> group(columns: ["_measurement"])
  |> aggregateWindow(every: %s, fn: median, createEmpty: false, timeSrc: "_start")
  |> group()
  |> sort(columns: ["_time"])
`, fluxStrings(zone.Measurements()...), reg.MinValidVoltage, reg.MaxValidVoltage, reg.ReadingWindow)
	var readings []reg.SensorReading
	err := s.querier.each(ctx, period, pipeline, func(record *query.FluxRecord) {
		if voltage := number(record, "_value"); voltage != nil {
			readings = append(readings, reg.NewSensorReading(text(record, "_measurement"), *voltage, record.Time()))
		}
	})
	if err != nil {
		return nil, fmt.Errorf("error querying soil moisture: %w", err)
	}
	return readings, nil
}

func NewSensorReadingRepository(querier *Querier) *SensorReadingRepository {
	return &SensorReadingRepository{querier: querier}
}
