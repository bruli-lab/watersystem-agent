package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bruli-lab/go-core/cqs"
	"github.com/bruli-lab/go-core/event"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const (
	SendReportCommandName = "send_report"

	reportPeriod       = 24 * time.Hour
	reportQueryTimeout = time.Minute
)

var (
	ErrIncompleteReport = errors.New("the report was sent without some data")
	errUnexpectedResult = errors.New("unexpected query result")
)

type SendReportCommand struct {
	Zones []string
	At    time.Time
}

func (s SendReportCommand) Name() string {
	return SendReportCommandName
}

type SendReport struct {
	queries   cqs.QueryHandler
	publisher ReportPublisher
}

func (s SendReport) Handle(ctx context.Context, command cqs.Command) ([]event.Event, error) {
	cmd, ok := command.(SendReportCommand)
	if !ok {
		return nil, cqs.NewInvalidCommandError(SendReportCommandName, command.Name())
	}
	var (
		summaries  []*reg.Summary
		unread     []string
		readErrors []error
	)
	for _, zone := range cmd.Zones {
		query := FindZoneSummaryQuery{Zone: zone, From: cmd.At.Add(-reportPeriod), To: cmd.At}
		summary, err := find[*reg.Summary](ctx, s.queries, query)
		if err != nil {
			unread = append(unread, zone)
			readErrors = append(readErrors, fmt.Errorf("%s: %w", zone, err))
			continue
		}
		summaries = append(summaries, summary)
	}
	forecast, err := find[[]reg.Forecast](ctx, s.queries, FindForecastQuery{From: cmd.At, To: cmd.At.Add(reportPeriod)})
	if err != nil {
		readErrors = append(readErrors, fmt.Errorf("forecast: %w", err))
	}
	if err := s.publisher.Publish(ctx, reg.NewReport(summaries, unread, forecast)); err != nil {
		return nil, errors.Join(append(readErrors, err)...)
	}
	if len(readErrors) > 0 {
		return nil, fmt.Errorf("%w: %w", ErrIncompleteReport, errors.Join(readErrors...))
	}
	return nil, nil
}

func find[Result any](ctx context.Context, queries cqs.QueryHandler, query cqs.Query) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, reportQueryTimeout)
	defer cancel()
	var empty Result
	answer, err := queries.Handle(ctx, query)
	if err != nil {
		return empty, err
	}
	result, ok := answer.(Result)
	if !ok {
		return empty, errUnexpectedResult
	}
	return result, nil
}

func NewSendReport(queries cqs.QueryHandler, publisher ReportPublisher) *SendReport {
	return &SendReport{queries: queries, publisher: publisher}
}
