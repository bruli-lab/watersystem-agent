package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bruli-lab/watersystem-agent/internal/bootstrap"
	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/infra/mcp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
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
	err = mcp.NewServer(queries, zones.Names(), location, time.Now).Run(ctx, &sdk.StdioTransport{})
	if ctx.Err() != nil {
		return nil
	}
	return err
}
