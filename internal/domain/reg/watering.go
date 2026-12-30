package reg

import "time"

const PredictionMatchWindow = 3 * time.Minute

type Watering struct {
	at             time.Time
	duration       time.Duration
	moistureBefore *float64
	prediction     *Prediction
}

func NewWatering(at time.Time, duration time.Duration) Watering {
	return Watering{at: at, duration: duration}
}

func (w Watering) At() time.Time {
	return w.at
}

func (w Watering) Duration() time.Duration {
	return w.duration
}

func (w Watering) MoistureBefore() *float64 {
	return w.moistureBefore
}

func (w Watering) Prediction() *Prediction {
	return w.prediction
}

type Waterings []Watering

func (w Waterings) Explain(moistures Moistures, predictions []Prediction) Waterings {
	explained := make(Waterings, len(w))
	for i, watering := range w {
		watering.moistureBefore = moistures.Before(watering.at)
		explained[i] = watering
	}
	for i := range predictions {
		if !predictions[i].executed {
			continue
		}
		if closest := explained.closestUnexplained(predictions[i].at); closest != nil {
			closest.prediction = &predictions[i]
		}
	}
	return explained
}

func (w Waterings) closestUnexplained(at time.Time) *Watering {
	var closest *Watering
	distance := PredictionMatchWindow + 1
	for i := range w {
		if d := w[i].at.Sub(at).Abs(); w[i].prediction == nil && d < distance {
			closest, distance = &w[i], d
		}
	}
	return closest
}
