//go:build functional

package functional_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/demo"
)

var (
	readOnlyToken string
	binaries      string
)

func TestMain(m *testing.M) {
	os.Exit(runWithData(m))
}

func runWithData(m *testing.M) int {
	ctx := context.Background()
	now := time.Now()
	token, err := demo.SeedInflux(ctx, now)
	if err == nil {
		err = demo.SeedPostgres(ctx, now)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error seeding data:", err)
		return 1
	}
	readOnlyToken = token
	if binaries, err = os.MkdirTemp("", "watersystem-agent"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(binaries) }()
	output, err := exec.CommandContext(ctx, "go", "build", "-o", binaries, "../../cmd/consulta", "../../cmd/mcp").CombinedOutput()
	if err != nil {
		fmt.Fprintln(os.Stderr, string(output))
		return 1
	}
	return m.Run()
}

func command(ctx context.Context, name, influxToken string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, filepath.Join(binaries, name), args...)
	cmd.Env = append(os.Environ(),
		"INFLUXDB_URL="+demo.InfluxURL, "INFLUXDB_TOKEN="+influxToken, "INFLUXDB_ORG="+demo.Org, "INFLUXDB_BUCKET="+demo.Bucket,
		"POSTGRES_HOST="+demo.PostgresHost, "POSTGRES_PORT="+demo.PostgresPort, "POSTGRES_DATABASE="+demo.Database,
		"POSTGRES_USER="+demo.ReaderUser, "POSTGRES_PASSWORD="+demo.LocalPassword, "ZONES_FILE=../../config/zones.json",
	)
	return cmd
}
