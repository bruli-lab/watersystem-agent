package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/bruli-lab/go-core/cqs"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const defaultHours = 24

var (
	ErrInvalidHours     = errors.New("-hores ha de ser més gran que 0")
	ErrUnexpectedResult = errors.New("unexpected query result")
)

type Command struct {
	queries  cqs.QueryHandler
	zones    []string
	location *time.Location
	now      func() time.Time
	out      io.Writer
}

func (c Command) Run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("consulta", flag.ContinueOnError)
	zone := flags.String("zona", "", "només aquesta zona (per defecte, totes)")
	hours := flags.Int("hores", defaultHours, "quantes hores enrere")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *hours <= 0 {
		return ErrInvalidHours
	}
	zones := c.zones
	if *zone != "" {
		zones = []string{*zone}
	}
	to := c.now()
	from := to.Add(-time.Duration(*hours) * time.Hour)
	for _, name := range zones {
		if err := c.printSummary(ctx, app.FindZoneSummaryQuery{Zone: name, From: from, To: to}); err != nil {
			return err
		}
	}
	return nil
}

func (c Command) printSummary(ctx context.Context, query app.FindZoneSummaryQuery) error {
	result, err := c.queries.Handle(ctx, query)
	if err != nil {
		return err
	}
	summary, ok := result.(*reg.Summary)
	if !ok {
		return fmt.Errorf("%w: %T", ErrUnexpectedResult, result)
	}
	_, err = io.WriteString(c.out, newSummaryView(summary, c.location).String())
	return err
}

func New(queries cqs.QueryHandler, zones []string, location *time.Location, now func() time.Time, out io.Writer) *Command {
	return &Command{queries: queries, zones: zones, location: location, now: now, out: out}
}
