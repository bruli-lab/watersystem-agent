package app

import (
	"context"
	"time"

	"github.com/bruli-lab/go-core/cqs"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const FindForecastQueryName = "find_forecast"

type FindForecastQuery struct {
	From, To time.Time
}

func (f FindForecastQuery) Name() string {
	return FindForecastQueryName
}

type FindForecast struct {
	repo ForecastRepository
}

func (f FindForecast) Handle(ctx context.Context, query cqs.Query) (any, error) {
	q, ok := query.(FindForecastQuery)
	if !ok {
		return nil, cqs.NewInvalidQueryError(FindForecastQueryName, query.Name())
	}
	period, err := reg.NewPeriod(q.From, q.To)
	if err != nil {
		return nil, err
	}
	forecast, err := f.repo.Find(ctx, period)
	if err != nil {
		return nil, err
	}
	return forecast, nil
}

func NewFindForecast(repo ForecastRepository) *FindForecast {
	return &FindForecast{repo: repo}
}
