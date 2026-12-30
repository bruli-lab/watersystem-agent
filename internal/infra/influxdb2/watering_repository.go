package influxdb2

import (
	"context"
	"fmt"
	"time"

	"github.com/influxdata/influxdb-client-go/v2/api/query"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const oldFertilizerSuffix = " with fertilizer"

type WateringRepository struct {
	querier *Querier
}

func (w WateringRepository) FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) (reg.Waterings, error) {
	pipeline := fmt.Sprintf(`  |> filter(fn: (r) => r._measurement == "logs" and r._field == "seconds")
  |> filter(fn: (r) => contains(set: %s, value: r.zone))
  |> group()
  |> sort(columns: ["_time"])
`, fluxStrings(zone.Name(), zone.Name()+oldFertilizerSuffix))
	var waterings reg.Waterings
	err := w.querier.each(ctx, period, pipeline, func(record *query.FluxRecord) {
		if seconds := number(record, "_value"); seconds != nil {
			waterings = append(waterings, reg.NewWatering(record.Time(), time.Duration(*seconds*float64(time.Second))))
		}
	})
	if err != nil {
		return nil, fmt.Errorf("error querying waterings: %w", err)
	}
	return waterings, nil
}

func NewWateringRepository(querier *Querier) *WateringRepository {
	return &WateringRepository{querier: querier}
}
