package bootstrap

import (
	"database/sql"
	"errors"

	"github.com/bruli-lab/go-core/cqs"
	_ "github.com/lib/pq"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/infra/influxdb2"
	"github.com/bruli-lab/watersystem-agent/internal/infra/postgres"
)

type Queries struct {
	cqs.QueryBus
	db     *sql.DB
	influx *influxdb2.Querier
}

func NewQueries(conf *config.Config, zones reg.Zones) (*Queries, error) {
	db, err := sql.Open("postgres", conf.PostgresReadOnlyDataSource())
	if err != nil {
		return nil, errors.New("invalid PostgreSQL configuration")
	}
	influx := influxdb2.NewQuerier(conf.InfluxDBURL, conf.InfluxDBToken, conf.InfluxDBOrg, conf.InfluxDBBucket)
	bus := cqs.NewQueryBus()
	bus.Subscribe(app.FindZoneSummaryQueryName, app.NewFindZoneSummary(zones, app.ZoneSummaryRepositories{
		SensorReadings: influxdb2.NewSensorReadingRepository(influx),
		Waterings:      influxdb2.NewWateringRepository(influx),
		Skipped:        influxdb2.NewSkippedWateringRepository(influx),
		Predictions:    postgres.NewPredictionRepository(db),
		Weather:        influxdb2.NewWeatherRepository(influx),
	}))
	bus.Subscribe(app.FindForecastQueryName, app.NewFindForecast(influxdb2.NewForecastRepository(influx)))
	return &Queries{QueryBus: bus, db: db, influx: influx}, nil
}

func (q *Queries) Close() {
	q.influx.Close()
	_ = q.db.Close()
}
