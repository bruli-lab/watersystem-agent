//go:build infra

package postgres_test

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/demo"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
	"github.com/bruli-lab/watersystem-agent/internal/infra/postgres"
)

func open(t *testing.T, user string) *sql.DB {
	t.Helper()
	conf := config.Config{
		PostgresHost: demo.PostgresHost, PostgresPort: demo.PostgresPort, PostgresDatabase: demo.Database,
		PostgresUser: user, PostgresPassword: demo.LocalPassword, PostgresSSLMode: "disable",
	}
	db, err := sql.Open("postgres", conf.PostgresReadOnlyDataSource())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPredictionRepository(t *testing.T) {
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)
	require.NoError(t, demo.SeedPostgres(t.Context(), now))
	period := fixtures.PeriodBuilder{From: &yesterday, To: &now}.Build(t)
	repo := postgres.NewPredictionRepository(open(t, demo.ReaderUser))

	t.Run(`Given a PredictionRepository,
	when FindByZone is called on a zone with a prediction,
	then it returns it with percentages`, func(t *testing.T) {
		predictions, err := repo.FindByZone(t.Context(), fixtures.ZoneBuilder{}.Build(t), period)
		require.NoError(t, err)
		require.Len(t, predictions, 1)
		require.InDelta(t, 50.1, *predictions[0].MoistureBefore(), 0.1)
		require.InDelta(t, 92, *predictions[0].MoistureAfter(), 0.1)
		require.True(t, *predictions[0].ReachedTarget())
	})
	t.Run(`Given a PredictionRepository,
	when FindByZone is called on a zone without predictions,
	then it returns none and no error`, func(t *testing.T) {
		predictions, err := repo.FindByZone(t.Context(), fixtures.ZoneBuilder{Name: new("another")}.Build(t), period)
		require.NoError(t, err)
		require.Empty(t, predictions)
	})
	t.Run(`Given the administrator user,
	when it deletes through the read only data source,
	then PostgreSQL rejects it`, func(t *testing.T) {
		_, err := open(t, "postgres").ExecContext(t.Context(), "DELETE FROM model_predictions")
		require.ErrorContains(t, err, "read-only transaction")
	})
}
