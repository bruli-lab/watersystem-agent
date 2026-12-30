package reg

type SummaryData struct {
	Moistures   Moistures
	Waterings   Waterings
	Skipped     []SkippedWatering
	Predictions []Prediction
	Weather     []Weather
}

type Summary struct {
	zone   string
	period Period
	gaps   []Period
	data   SummaryData
}

func NewSummary(zone Zone, period Period, data *SummaryData) *Summary {
	moistures := data.Moistures.Within(period)
	return &Summary{
		zone:   zone.name,
		period: period,
		gaps:   moistures.Gaps(period),
		data: SummaryData{
			Moistures:   moistures,
			Waterings:   data.Waterings.Explain(data.Moistures, data.Predictions),
			Skipped:     data.Skipped,
			Predictions: within(data.Predictions, period),
			Weather:     data.Weather,
		},
	}
}

func (s *Summary) Zone() string {
	return s.zone
}

func (s *Summary) Period() Period {
	return s.period
}

func (s *Summary) Gaps() []Period {
	return s.gaps
}

func (s *Summary) Moistures() Moistures {
	return s.data.Moistures
}

func (s *Summary) Waterings() Waterings {
	return s.data.Waterings
}

func (s *Summary) Skipped() []SkippedWatering {
	return s.data.Skipped
}

func (s *Summary) Predictions() []Prediction {
	return s.data.Predictions
}

func (s *Summary) Weather() []Weather {
	return s.data.Weather
}
