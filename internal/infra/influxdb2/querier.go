package influxdb2

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	influxdb "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api/query"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type Querier struct {
	client      influxdb.Client
	org, bucket string
}

func NewQuerier(url, token, org, bucket string) *Querier {
	return &Querier{client: influxdb.NewClient(url, token), org: org, bucket: bucket}
}

func (q *Querier) Close() {
	q.client.Close()
}

func (q *Querier) each(ctx context.Context, period reg.Period, pipeline string, visit func(*query.FluxRecord)) error {
	flux := fmt.Sprintf("from(bucket: %s)\n  |> range(start: %s, stop: %s)\n%s",
		strconv.Quote(q.bucket), fluxTime(period.From()), fluxTime(period.To()), pipeline)
	result, err := q.client.QueryAPI(q.org).Query(ctx, flux)
	if err != nil {
		return err
	}
	defer func() { _ = result.Close() }()
	for result.Next() {
		visit(result.Record())
	}
	return result.Err()
}

func fluxTime(at time.Time) string {
	return at.UTC().Format(time.RFC3339Nano)
}

func fluxStrings(values ...string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = strconv.Quote(value)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func pivotedMeasurement(measurement string) string {
	return fmt.Sprintf(`  |> filter(fn: (r) => r._measurement == %q)
  |> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")
  |> group()
  |> sort(columns: ["_time"])
`, measurement)
}

func number(record *query.FluxRecord, column string) *float64 {
	switch value := record.ValueByKey(column).(type) {
	case float64:
		return &value
	case int64:
		return new(float64(value))
	default:
		return nil
	}
}

func boolean(record *query.FluxRecord, column string) *bool {
	value, ok := record.ValueByKey(column).(bool)
	if !ok {
		return nil
	}
	return &value
}

func text(record *query.FluxRecord, column string) string {
	value, _ := record.ValueByKey(column).(string)
	return value
}
