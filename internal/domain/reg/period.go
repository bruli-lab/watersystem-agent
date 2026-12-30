package reg

import (
	"errors"
	"time"
)

var ErrInvalidPeriod = errors.New("the end of the period must be after its start")

type Period struct {
	from, to time.Time
}

func NewPeriod(from, to time.Time) (Period, error) {
	if !to.After(from) {
		return Period{}, ErrInvalidPeriod
	}
	return Period{from: from, to: to}, nil
}

func (p Period) From() time.Time {
	return p.from
}

func (p Period) To() time.Time {
	return p.to
}

func (p Period) Contains(at time.Time) bool {
	return !at.Before(p.from) && at.Before(p.to)
}

func (p Period) Extend(before, after time.Duration) Period {
	return Period{from: p.from.Add(-before), to: p.to.Add(after)}
}
