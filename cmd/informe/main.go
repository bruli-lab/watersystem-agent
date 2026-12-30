package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/bruli-lab/go-core/cqs"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/bootstrap"
	"github.com/bruli-lab/watersystem-agent/internal/config"
	"github.com/bruli-lab/watersystem-agent/internal/infra/ntfy"
)

const timeout = 5 * time.Minute

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	err := run(ctx)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	if err != nil && !errors.Is(err, app.ErrIncompleteReport) {
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	conf, err := config.New()
	if err != nil {
		return err
	}
	ntfyConf, err := config.NewNtfy()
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
	publisher := ntfy.NewPublisher(ntfyConf.URL, ntfyConf.Topic, ntfyConf.User, ntfyConf.Password, location)
	commands := cqs.NewCommandBus()
	commands.Subscribe(app.SendReportCommandName, app.NewSendReport(queries, publisher))
	_, err = commands.Handle(ctx, app.SendReportCommand{Zones: zones.Names(), At: time.Now()})
	return err
}
