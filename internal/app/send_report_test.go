package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bruli-lab/go-core/cqs"
	"github.com/stretchr/testify/require"

	"github.com/bruli-lab/watersystem-agent/internal/app"
	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
	"github.com/bruli-lab/watersystem-agent/internal/fixtures"
)

func TestSendReport_Handle(t *testing.T) {
	t.Parallel()
	errTest := errors.New("error")
	command := app.SendReportCommand{Zones: []string{fixtures.ZoneName}, At: fixtures.Noon()}
	tests := []struct {
		name                                string
		summary                             any
		summaryErr, forecastErr, publishErr error
		expectedErrs                        []error
		expectedUnread                      []string
	}{
		{name: "and everything succeeds, then it publishes the summary"},
		{
			name: "and a zone fails, then it publishes the report without it and says so", summaryErr: errTest,
			expectedErrs: []error{app.ErrIncompleteReport, errTest}, expectedUnread: []string{fixtures.ZoneName},
		},
		{
			name: "and a zone returns something else, then it publishes the report without it", summary: 1,
			expectedErrs: []error{app.ErrIncompleteReport}, expectedUnread: []string{fixtures.ZoneName},
		},
		{
			name: "and the forecast fails, then it publishes the report and says so", forecastErr: errTest,
			expectedErrs: []error{app.ErrIncompleteReport, errTest},
		},
		{name: "and publish fails, then it returns same error", publishErr: errTest, expectedErrs: []error{errTest}},
	}
	for _, tt := range tests {
		t.Run(`Given a SendReport command handler,
		when Handle method is called `+tt.name, func(t *testing.T) {
			t.Parallel()
			summary := tt.summary
			if summary == nil {
				summary = reg.NewSummary(fixtures.ZoneBuilder{}.Build(t), fixtures.PeriodBuilder{}.Build(t), &reg.SummaryData{})
			}
			queries := &cqs.QueryHandlerMock{HandleFunc: func(_ context.Context, query cqs.Query) (any, error) {
				if query.Name() == app.FindForecastQueryName {
					return []reg.Forecast{reg.NewForecast(fixtures.Noon(), nil, nil, nil)}, tt.forecastErr
				}
				return summary, tt.summaryErr
			}}
			publisher := &ReportPublisherMock{PublishFunc: func(context.Context, *reg.Report) error { return tt.publishErr }}
			_, err := app.NewSendReport(queries, publisher).Handle(t.Context(), command)
			if len(tt.expectedErrs) == 0 {
				require.NoError(t, err)
			}
			for _, expected := range tt.expectedErrs {
				require.ErrorIs(t, err, expected)
			}
			if tt.publishErr != nil {
				require.NotErrorIs(t, err, app.ErrIncompleteReport)
			}
			require.Len(t, publisher.PublishCalls(), 1)
			report := publisher.PublishCalls()[0].Report
			require.Equal(t, tt.expectedUnread, report.UnreadZones())
			require.Len(t, report.Summaries(), 1-len(tt.expectedUnread))
			expectedQuery := app.FindZoneSummaryQuery{Zone: fixtures.ZoneName, From: command.At.Add(-24 * time.Hour), To: command.At}
			require.Equal(t, expectedQuery, queries.HandleCalls()[0].Query)
		})
	}
	t.Run(`Given a SendReport command handler,
	when Handle method is called with another command,
	then it returns an invalid command error`, func(t *testing.T) {
		t.Parallel()
		_, err := app.NewSendReport(nil, nil).Handle(t.Context(), invalidQuery{})
		require.ErrorAs(t, err, new(cqs.InvalidCommandError))
	})
}
