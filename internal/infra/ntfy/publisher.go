package ntfy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const timeout = 10 * time.Second

type message struct {
	Topic   string   `json:"topic"`
	Title   string   `json:"title"`
	Message string   `json:"message"`
	Tags    []string `json:"tags"`
}

type Publisher struct {
	url, topic, user, password string
	location                   *time.Location
	client                     *http.Client
}

func NewPublisher(url, topic, user, password string, location *time.Location) *Publisher {
	return &Publisher{
		url: url, topic: topic, user: user, password: password, location: location,
		client: &http.Client{Timeout: timeout},
	}
}

func (p *Publisher) Publish(ctx context.Context, report *reg.Report) error {
	body, err := json.Marshal(newMessage(p.topic, report, p.location))
	if err != nil {
		return fmt.Errorf("error encoding the report: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("error creating the ntfy request: %w", err)
	}
	request.SetBasicAuth(p.user, p.password)
	request.Header.Set("Content-Type", "application/json")
	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("error calling ntfy: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("ntfy returned status %d", response.StatusCode)
	}
	return nil
}
