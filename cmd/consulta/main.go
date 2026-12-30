package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/bruli-lab/go-core/cqs"
	_ "github.com/lib/pq"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/infra/cli"
	"github.com/bruli-lab/watersystem-agent/internal/infra/influxdb2"
	"github.com/bruli-lab/watersystem-agent/internal/infra/postgres"
)

const timeout = time.Minute

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	conf, err := config.New()
	if err != nil {
		return err
	}
	zones, err := config.LoadZones(conf.ZonesFile)
	if err != nil {
		return err
	}
	location, err := time.LoadLocation(conf.TimeZone)
	if err != nil {
		return err
	}
	db, err := sql.Open("postgres", conf.PostgresReadOnlyDataSource())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	influx := influxdb2.NewQuerier(conf.InfluxDBURL, conf.InfluxDBToken, conf.InfluxDBOrg, conf.InfluxDBBucket)
	defer influx.Close()

	bus := cqs.NewQueryBus()
	bus.Subscribe(app.FindZoneSummaryQueryName, app.NewFindZoneSummary(zones, app.ZoneSummaryRepositories{
		SensorReadings: influxdb2.NewSensorReadingRepository(influx),
		Waterings:      influxdb2.NewWateringRepository(influx),
		Skipped:        influxdb2.NewSkippedWateringRepository(influx),
		Predictions:    postgres.NewPredictionRepository(db),
		Weather:        influxdb2.NewWeatherRepository(influx),
	}))
	bus.Subscribe(app.FindForecastQueryName, app.NewFindForecast(influxdb2.NewForecastRepository(influx)))

	return cli.New(bus, zones.Names(), location, time.Now, os.Stdout).Run(ctx, os.Args[1:])
}
