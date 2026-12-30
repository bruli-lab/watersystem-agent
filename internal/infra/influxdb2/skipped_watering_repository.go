package influxdb2

import (
	"context"
	"fmt"
	"strconv"

	"github.com/influxdata/influxdb-client-go/v2/api/query"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type SkippedWateringRepository struct {
	querier *Querier
}

func (s SkippedWateringRepository) FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) ([]reg.SkippedWatering, error) {
	pipeline := fmt.Sprintf(`  |> filter(fn: (r) => r._measurement == "watering_skipped")
  |> filter(fn: (r) => not exists r.zone or r.zone == %s)
  |> filter(fn: (r) => r._field == "count" or r._field == "moisture")
  |> map(fn: (r) => ({r with _value: float(v: r._value)}))
  |> pivot(rowKey: ["_time", "reason"], columnKey: ["_field"], valueColumn: "_value")
  |> group()
  |> sort(columns: ["_time"])
`, strconv.Quote(zone.Name()))
	var skipped []reg.SkippedWatering
	err := s.querier.each(ctx, period, pipeline, func(record *query.FluxRecord) {
		skipped = append(skipped, reg.NewSkippedWatering(zone, record.Time(), text(record, "reason"), number(record, "moisture")))
	})
	if err != nil {
		return nil, fmt.Errorf("error querying skipped waterings: %w", err)
	}
	return skipped, nil
}

func NewSkippedWateringRepository(querier *Querier) *SkippedWateringRepository {
	return &SkippedWateringRepository{querier: querier}
}
