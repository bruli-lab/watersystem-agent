//go:build functional

package functional_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/demo"
)

func TestConsulta(t *testing.T) {
	now := time.Now()
	token, err := demo.SeedInflux(t.Context(), now)
	require.NoError(t, err)
	require.NoError(t, demo.SeedPostgres(t.Context(), now))
	binary := filepath.Join(t.TempDir(), "consulta")
	built, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "../../cmd/consulta").CombinedOutput()
	require.NoError(t, err, string(built))

	run := func(influxToken string, args ...string) (string, error) {
		command := exec.CommandContext(t.Context(), binary, args...)
		command.Env = append(os.Environ(),
			"INFLUXDB_URL="+demo.InfluxURL, "INFLUXDB_TOKEN="+influxToken, "INFLUXDB_ORG="+demo.Org, "INFLUXDB_BUCKET="+demo.Bucket,
			"POSTGRES_HOST="+demo.PostgresHost, "POSTGRES_PORT="+demo.PostgresPort, "POSTGRES_DATABASE="+demo.Database,
			"POSTGRES_USER="+demo.ReaderUser, "POSTGRES_PASSWORD="+demo.LocalPassword, "ZONES_FILE=../../config/zones.json",
		)
		output, err := command.CombinedOutput()
		return string(output), err
	}

	t.Run(`Given a day with waterings,
	when consulta runs without arguments,
	then it explains both zones`, func(t *testing.T) {
		output, err := run(token)
		require.NoError(t, err, output)
		require.Contains(t, output, "27 s, humitat abans 50 %, decidit pel model (pessimistic moisture below 40), després 92 %")
		require.Contains(t, output, "20 s, humitat abans 39 %, origen no registrat")
		require.Contains(t, output, "Sensor sense lectures vàlides")
		require.Contains(t, output, "Pluja: primera detecció")
	})
	t.Run(`Given an unknown zone,
	when consulta runs,
	then it fails and names it`, func(t *testing.T) {
		output, err := run(token, "-zona", "Foo")
		require.Error(t, err)
		require.Contains(t, output, `"Foo"`)
	})
	t.Run(`Given a wrong token,
	when consulta runs,
	then it fails instead of saying that there are no data`, func(t *testing.T) {
		output, err := run("wrong")
		require.Error(t, err)
		require.NotContains(t, output, "Regs: cap")
	})
}
