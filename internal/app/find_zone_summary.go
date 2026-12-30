package app

import (
	"context"
	"time"

	"github.com/bruli-lab/go-core/cqs"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const FindZoneSummaryQueryName = "find_zone_summary"

type FindZoneSummaryQuery struct {
	Zone     string
	From, To time.Time
}

func (f FindZoneSummaryQuery) Name() string {
	return FindZoneSummaryQueryName
}

type ZoneSummaryRepositories struct {
	SensorReadings SensorReadingRepository
	Waterings      WateringRepository
	Skipped        SkippedWateringRepository
	Predictions    PredictionRepository
	Weather        WeatherRepository
}

type FindZoneSummary struct {
	zones reg.Zones
	repos ZoneSummaryRepositories
}

func (f FindZoneSummary) Handle(ctx context.Context, query cqs.Query) (any, error) {
	q, ok := query.(FindZoneSummaryQuery)
	if !ok {
		return nil, cqs.NewInvalidQueryError(FindZoneSummaryQueryName, query.Name())
	}
	zone, err := f.zones.Find(q.Zone)
	if err != nil {
		return nil, err
	}
	period, err := reg.NewPeriod(q.From, q.To)
	if err != nil {
		return nil, err
	}
	data, err := f.read(ctx, zone, period)
	if err != nil {
		return nil, err
	}
	return reg.NewSummary(zone, period, data), nil
}

func (f FindZoneSummary) read(ctx context.Context, zone reg.Zone, period reg.Period) (*reg.SummaryData, error) {
	readings, err := f.repos.SensorReadings.FindByZone(ctx, zone, period.Extend(reg.MaxSensorSilence+2*reg.ReadingWindow, 0))
	if err != nil {
		return nil, err
	}
	predictions, err := f.repos.Predictions.FindByZone(ctx, zone, period.Extend(reg.PredictionMatchWindow, reg.PredictionMatchWindow))
	if err != nil {
		return nil, err
	}
	waterings, err := f.repos.Waterings.FindByZone(ctx, zone, period)
	if err != nil {
		return nil, err
	}
	skipped, err := f.repos.Skipped.FindByZone(ctx, zone, period)
	if err != nil {
		return nil, err
	}
	weather, err := f.repos.Weather.Find(ctx, period)
	if err != nil {
		return nil, err
	}
	return &reg.SummaryData{
		Moistures:   reg.NewMoistures(zone, readings),
		Waterings:   waterings,
		Skipped:     skipped,
		Predictions: predictions,
		Weather:     weather,
	}, nil
}

func NewFindZoneSummary(zones reg.Zones, repos ZoneSummaryRepositories) *FindZoneSummary {
	return &FindZoneSummary{zones: zones, repos: repos}
}
