package app

import (
	"context"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

//go:generate go tool moq -rm -out repositories_mock_test.go -pkg app_test . SensorReadingRepository WateringRepository SkippedWateringRepository PredictionRepository WeatherRepository ForecastRepository ReportPublisher

type SensorReadingRepository interface {
	FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) ([]reg.SensorReading, error)
}

type WateringRepository interface {
	FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) (reg.Waterings, error)
}

type SkippedWateringRepository interface {
	FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) ([]reg.SkippedWatering, error)
}

type PredictionRepository interface {
	FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) ([]reg.Prediction, error)
}

type WeatherRepository interface {
	Find(ctx context.Context, period reg.Period) ([]reg.Weather, error)
}

type ForecastRepository interface {
	Find(ctx context.Context, period reg.Period) ([]reg.Forecast, error)
}

type ReportPublisher interface {
	Publish(ctx context.Context, report *reg.Report) error
}
