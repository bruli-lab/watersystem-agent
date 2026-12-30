package main

import (
	"context"
	"fmt"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/bruli-lab/watersystem-agent/internal/bootstrap"
	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/infra/cli"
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
	queries, err := bootstrap.NewQueries(conf, zones)
	if err != nil {
		return err
	}
	defer queries.Close()
	return cli.New(queries, zones.Names(), location, time.Now, os.Stdout).Run(ctx, os.Args[1:])
}
