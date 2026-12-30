//go:build infra

package influxdb2_test

import (
	"testing"
	"time"

	influxdb "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/demo"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
	"github.com/bruli-lab/watersystem-agent/internal/infra/influxdb2"
)

func TestRepositories(t *testing.T) {
	now := time.Now().Truncate(reg.ReadingWindow)
	yesterday, nextDays := now.Add(-24*time.Hour), now.Add(48*time.Hour)
	token, err := demo.SeedInflux(t.Context(), now)
	require.NoError(t, err)
	zones, err := config.LoadZones("../../../config/zones.json")
	require.NoError(t, err)
	big, err := zones.Find(demo.BigZone)
	require.NoError(t, err)
	small, err := zones.Find(demo.SmallZone)
	require.NoError(t, err)
	period := fixtures.PeriodBuilder{From: &yesterday, To: &now}.Build(t)
	querier := influxdb2.NewQuerier(demo.InfluxURL, token, demo.Org, demo.Bucket)
	t.Cleanup(querier.Close)

	t.Run(`Given a SensorReadingRepository`, func(t *testing.T) {
		repo := influxdb2.NewSensorReadingRepository(querier)
		t.Run(`when FindByZone is called on a zone with a broken reading,
		then it returns every 15 minutes without it`, func(t *testing.T) {
			readings, err := repo.FindByZone(t.Context(), big, period)
			require.NoError(t, err)
			moistures := reg.NewMoistures(big, readings)
			require.Len(t, moistures, 96)
			for _, moisture := range moistures {
				require.InDelta(t, 70, moisture.Percent(), 25)
			}
		})
		t.Run(`when FindByZone is called on a period without data,
		then it returns no readings and no error`, func(t *testing.T) {
			from, to := now.AddDate(0, 0, -9), now.AddDate(0, 0, -8)
			readings, err := repo.FindByZone(t.Context(), big, fixtures.PeriodBuilder{From: &from, To: &to}.Build(t))
			require.NoError(t, err)
			require.Empty(t, readings)
		})
		t.Run(`when FindByZone is called with a wrong token,
		then it returns an error`, func(t *testing.T) {
			wrong := influxdb2.NewQuerier(demo.InfluxURL, "wrong", demo.Org, demo.Bucket)
			defer wrong.Close()
			_, err := influxdb2.NewSensorReadingRepository(wrong).FindByZone(t.Context(), big, period)
			require.Error(t, err)
		})
	})
	t.Run(`Given a WateringRepository,
	when FindByZone is called,
	then it returns the waterings of that zone`, func(t *testing.T) {
		waterings, err := influxdb2.NewWateringRepository(querier).FindByZone(t.Context(), big, period)
		require.NoError(t, err)
		require.Len(t, waterings, 1)
		require.Equal(t, 27*time.Second, waterings[0].Duration())
	})
	t.Run(`Given a SkippedWateringRepository,
	when FindByZone is called,
	then it returns the ones of that zone and the ones of the whole system`, func(t *testing.T) {
		repo := influxdb2.NewSkippedWateringRepository(querier)
		skipped, err := repo.FindByZone(t.Context(), big, period)
		require.NoError(t, err)
		require.Len(t, skipped, 5)
		require.InDelta(t, 70, *skipped[4].Moisture(), 0.01)
		skipped, err = repo.FindByZone(t.Context(), small, period)
		require.NoError(t, err)
		require.Len(t, skipped, 4)
		require.Equal(t, "raining", skipped[0].Reason())
	})
	t.Run(`Given a WeatherRepository,
	when Find is called,
	then it returns every measure`, func(t *testing.T) {
		weather, err := influxdb2.NewWeatherRepository(querier).Find(t.Context(), period)
		require.NoError(t, err)
		require.Len(t, weather, 144)
		require.NotNil(t, weather[0].Raining())
		require.InDelta(t, 65, *weather[0].Humidity(), 0)
	})
	t.Run(`Given a ForecastRepository,
	when Find is called,
	then it returns every hour`, func(t *testing.T) {
		thisHour := now.Truncate(time.Hour)
		forecast, err := influxdb2.NewForecastRepository(querier).
			Find(t.Context(), fixtures.PeriodBuilder{From: &thisHour, To: &nextDays}.Build(t))
		require.NoError(t, err)
		require.Len(t, forecast, 24)
		require.InDelta(t, 5, *forecast[5].RainProbability(), 0)
	})
	t.Run(`Given the read-only token,
	when a point is written with it,
	then InfluxDB rejects it`, func(t *testing.T) {
		client := influxdb.NewClient(demo.InfluxURL, token)
		defer client.Close()
		err := client.WriteAPIBlocking(demo.Org, demo.Bucket).
			WritePoint(t.Context(), write.NewPoint("logs", nil, map[string]any{"seconds": 1}, now))
		require.Error(t, err)
	})
}
