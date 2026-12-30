package reg

import "time"

type PredictionRecord struct {
	At                time.Time
	Reason            string
	Executed          bool
	VoltageBefore     float64
	VoltageAfter      *float64
	ReachedTarget     *bool
	PredictedDuration time.Duration
}

type Prediction struct {
	at                            time.Time
	reason                        string
	executed                      bool
	duration                      time.Duration
	moistureBefore, moistureAfter *float64
	reachedTarget                 *bool
}

func NewPrediction(zone Zone, record *PredictionRecord) Prediction {
	return Prediction{
		at:             record.At,
		reason:         record.Reason,
		executed:       record.Executed,
		duration:       record.PredictedDuration,
		moistureBefore: zone.optionalPercent(&record.VoltageBefore, record.At),
		moistureAfter:  zone.optionalPercent(record.VoltageAfter, record.At),
		reachedTarget:  record.ReachedTarget,
	}
}

func (p Prediction) At() time.Time {
	return p.at
}

func (p Prediction) Reason() string {
	return p.reason
}

func (p Prediction) Executed() bool {
	return p.executed
}

func (p Prediction) Duration() time.Duration {
	return p.duration
}

func (p Prediction) MoistureBefore() *float64 {
	return p.moistureBefore
}

func (p Prediction) MoistureAfter() *float64 {
	return p.moistureAfter
}

func (p Prediction) ReachedTarget() *bool {
	return p.reachedTarget
}
