package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

const findPredictionsByZone = `
SELECT created_at, predicted_seconds, decision_reason, watering_executed, moisture_before, moisture_after, reached_target
FROM model_predictions
WHERE zone = $1 AND created_at >= $2 AND created_at < $3
ORDER BY created_at`

type PredictionRepository struct {
	db *sql.DB
}

func (p PredictionRepository) FindByZone(ctx context.Context, zone reg.Zone, period reg.Period) ([]reg.Prediction, error) {
	rows, err := p.db.QueryContext(ctx, findPredictionsByZone, zone.Name(), period.From(), period.To())
	if err != nil {
		return nil, fmt.Errorf("error querying predictions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var predictions []reg.Prediction
	for rows.Next() {
		var record reg.PredictionRecord
		var seconds float64
		if err := rows.Scan(&record.At, &seconds, &record.Reason, &record.Executed,
			&record.VoltageBefore, &record.VoltageAfter, &record.ReachedTarget); err != nil {
			return nil, fmt.Errorf("error reading prediction: %w", err)
		}
		record.PredictedDuration = time.Duration(seconds * float64(time.Second))
		predictions = append(predictions, reg.NewPrediction(zone, &record))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading predictions: %w", err)
	}
	return predictions, nil
}

func NewPredictionRepository(db *sql.DB) *PredictionRepository {
	return &PredictionRepository{db: db}
}
