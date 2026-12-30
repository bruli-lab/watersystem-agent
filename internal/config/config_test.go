package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/config"
)

var required = []string{
	"INFLUXDB_URL", "INFLUXDB_TOKEN", "INFLUXDB_ORG", "INFLUXDB_BUCKET",
	"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_DATABASE", "POSTGRES_USER", "POSTGRES_PASSWORD",
}

//nolint:paralleltest // t.Setenv does not allow parallel tests
func TestNew(t *testing.T) {
	for _, name := range required {
		t.Setenv(name, "value")
	}
	t.Run(`Given every required variable,
	when New is called,
	then it returns the config with its default values`, func(t *testing.T) {
		conf, err := config.New()
		require.NoError(t, err)
		require.Equal(t, "Europe/Madrid", conf.TimeZone)
	})
	for _, name := range required {
		t.Run(`Given an empty `+name+`,
		when New is called,
		then it returns an error that names it`, func(t *testing.T) {
			t.Setenv(name, "")
			_, err := config.New()
			require.ErrorContains(t, err, name)
		})
	}
	t.Run(`Given a password with special characters,
	when PostgresReadOnlyDataSource is called,
	then it escapes them and asks for read only sessions`, func(t *testing.T) {
		t.Setenv("POSTGRES_PASSWORD", "a/b@c")
		conf, err := config.New()
		require.NoError(t, err)
		require.Contains(t, conf.PostgresReadOnlyDataSource(), ":a%2Fb%40c@")
		require.Contains(t, conf.PostgresReadOnlyDataSource(), "default_transaction_read_only=on")
	})
}

func TestLoadZones(t *testing.T) {
	t.Parallel()
	t.Run(`Given the zones file of the project,
	when LoadZones is called,
	then it returns its zones`, func(t *testing.T) {
		t.Parallel()
		zones, err := config.LoadZones("../../config/zones.json")
		require.NoError(t, err)
		require.Equal(t, []string{"Bonsai big", "Bonsai small"}, zones.Names())
	})
	t.Run(`Given a file that does not exist,
	when LoadZones is called,
	then it returns an error`, func(t *testing.T) {
		t.Parallel()
		_, err := config.LoadZones("missing.json")
		require.ErrorIs(t, err, os.ErrNotExist)
	})
	const zoneStart = `{"zones":[{"name":"a","moisture_voltage_measurement":"m","calibrations":[`
	for name, content := range map[string]string{
		"with invalid json":           `{`,
		"without zones":               `{"zones":[]}`,
		"with a zone not calibrated":  `{"zones":[{"name":"a"}]}`,
		"with an invalid date":        zoneStart + `{"valid_from":"x","v40":2,"v100":1}]}]}`,
		"with an invalid calibration": zoneStart + `{"valid_from":"2026-01-01"}]}]}`,
	} {
		t.Run(`Given a file `+name+`,
		when LoadZones is called,
		then it returns an error`, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "zones.json")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			_, err := config.LoadZones(path)
			require.Error(t, err)
		})
	}
}

//nolint:paralleltest // t.Setenv does not allow parallel tests
func TestNewNtfy(t *testing.T) {
	names := []string{"NTFY_URL", "NTFY_TOPIC", "NTFY_USER", "NTFY_PASSWORD"}
	for _, name := range names {
		t.Setenv(name, "value")
	}
	t.Run(`Given every variable,
	when NewNtfy is called,
	then it returns the config`, func(t *testing.T) {
		conf, err := config.NewNtfy()
		require.NoError(t, err)
		require.Equal(t, "value", conf.Topic)
	})
	for _, name := range names {
		t.Run(`Given an empty `+name+`,
		when NewNtfy is called,
		then it returns an error that names it`, func(t *testing.T) {
			t.Setenv(name, "")
			_, err := config.NewNtfy()
			require.ErrorContains(t, err, name)
		})
	}
}
