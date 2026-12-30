package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bruli-lab/go-core/cqs"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
)

type invalidQuery struct{}

func (invalidQuery) Name() string {
	return "invalid"
}

func TestFindZoneSummary_Handle(t *testing.T) {
	t.Parallel()
	errTest := errors.New("error")
	from := fixtures.Noon()
	validQuery := app.FindZoneSummaryQuery{Zone: fixtures.ZoneName, From: from, To: from.Add(time.Hour)}
	tests := []struct {
		name                                                        string
		query                                                       cqs.Query
		readingsErr, wateringsErr, skippedErr, predictionsErr, wErr error
		expectedErr                                                 error
	}{
		{
			name:  "with an unknown zone, then it returns a not found error",
			query: app.FindZoneSummaryQuery{}, expectedErr: reg.ErrZoneNotFound,
		},
		{
			name:  "with an empty period, then it returns an invalid period error",
			query: app.FindZoneSummaryQuery{Zone: fixtures.ZoneName, From: from, To: from}, expectedErr: reg.ErrInvalidPeriod,
		},
		{name: "and readings fail, then it returns same error", query: validQuery, readingsErr: errTest, expectedErr: errTest},
		{name: "and waterings fail, then it returns same error", query: validQuery, wateringsErr: errTest, expectedErr: errTest},
		{name: "and skipped waterings fail, then it returns same error", query: validQuery, skippedErr: errTest, expectedErr: errTest},
		{name: "and predictions fail, then it returns same error", query: validQuery, predictionsErr: errTest, expectedErr: errTest},
		{name: "and weather fails, then it returns same error", query: validQuery, wErr: errTest, expectedErr: errTest},
		{name: "and everything is found, then it returns the summary", query: validQuery},
	}
	for _, tt := range tests {
		t.Run(`Given a FindZoneSummary query handler,
		when Handle method is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			zones, err := reg.NewZones([]reg.Zone{fixtures.ZoneBuilder{}.Build(t)})
			require.NoError(t, err)
			readings := &SensorReadingRepositoryMock{
				FindByZoneFunc: func(context.Context, reg.Zone, reg.Period) ([]reg.SensorReading, error) {
					return []reg.SensorReading{fixtures.SensorReadingBuilder{}.Build()}, tt.readingsErr
				},
			}
			handler := app.NewFindZoneSummary(zones, app.ZoneSummaryRepositories{
				SensorReadings: readings,
				Waterings: &WateringRepositoryMock{FindByZoneFunc: func(context.Context, reg.Zone, reg.Period) (reg.Waterings, error) {
					return reg.Waterings{reg.NewWatering(from, time.Second)}, tt.wateringsErr
				}},
				Skipped: &SkippedWateringRepositoryMock{
					FindByZoneFunc: func(context.Context, reg.Zone, reg.Period) ([]reg.SkippedWatering, error) {
						return nil, tt.skippedErr
					},
				},
				Predictions: &PredictionRepositoryMock{
					FindByZoneFunc: func(context.Context, reg.Zone, reg.Period) ([]reg.Prediction, error) {
						return []reg.Prediction{fixtures.PredictionBuilder{}.Build(t)}, tt.predictionsErr
					},
				},
				Weather: &WeatherRepositoryMock{
					FindFunc: func(context.Context, reg.Period) ([]reg.Weather, error) { return nil, tt.wErr },
				},
			})
			result, err := handler.Handle(t.Context(), tt.query)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.Nil(t, result)
				return
			}
			require.NoError(t, err)
			summary, ok := result.(*reg.Summary)
			require.True(t, ok)
			require.Len(t, summary.Moistures(), 1)
			require.NotNil(t, summary.Waterings()[0].Prediction())
			require.True(t, readings.FindByZoneCalls()[0].Period.From().Before(from))
		})
	}
	t.Run(`Given a FindZoneSummary query handler,
	when Handle method is called with another query,
	then it returns an invalid query error`, func(t *testing.T) {
		t.Parallel()
		_, err := app.NewFindZoneSummary(nil, app.ZoneSummaryRepositories{}).Handle(t.Context(), invalidQuery{})
		require.ErrorAs(t, err, new(cqs.InvalidQueryError))
	})
}

func TestFindForecast_Handle(t *testing.T) {
	t.Parallel()
	errTest := errors.New("error")
	from := fixtures.Noon()
	forecast := []reg.Forecast{reg.NewForecast(from, new(10.0), new(70.0), new(5.0))}
	validQuery := app.FindForecastQuery{From: from, To: from.Add(time.Hour)}
	tests := []struct {
		name        string
		query       cqs.Query
		findErr     error
		expectedErr error
	}{
		{
			name:  "with an empty period, then it returns an invalid period error",
			query: app.FindForecastQuery{}, expectedErr: reg.ErrInvalidPeriod,
		},
		{name: "and find fails, then it returns same error", query: validQuery, findErr: errTest, expectedErr: errTest},
		{name: "and find succeeds, then it returns the forecast", query: validQuery},
	}
	for _, tt := range tests {
		t.Run(`Given a FindForecast query handler,
		when Handle method is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			handler := app.NewFindForecast(&ForecastRepositoryMock{
				FindFunc: func(context.Context, reg.Period) ([]reg.Forecast, error) { return forecast, tt.findErr },
			})
			result, err := handler.Handle(t.Context(), tt.query)
			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, forecast, result)
		})
	}
	t.Run(`Given a FindForecast query handler,
	when Handle method is called with another query,
	then it returns an invalid query error`, func(t *testing.T) {
		t.Parallel()
		_, err := app.NewFindForecast(nil).Handle(t.Context(), invalidQuery{})
		require.ErrorAs(t, err, new(cqs.InvalidQueryError))
	})
}
