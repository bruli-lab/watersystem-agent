package reg

import "time"

type Weather struct {
	at                    time.Time
	temperature, humidity *float64
	raining               *bool
}

func NewWeather(at time.Time, temperature, humidity *float64, raining *bool) Weather {
	return Weather{at: at, temperature: temperature, humidity: humidity, raining: raining}
}

func (w Weather) At() time.Time {
	return w.at
}

func (w Weather) Temperature() *float64 {
	return w.temperature
}

func (w Weather) Humidity() *float64 {
	return w.humidity
}

func (w Weather) Raining() *bool {
	return w.raining
}

type Forecast struct {
	at                                     time.Time
	temperature, humidity, rainProbability *float64
}

func NewForecast(at time.Time, temperature, humidity, rainProbability *float64) Forecast {
	return Forecast{at: at, temperature: temperature, humidity: humidity, rainProbability: rainProbability}
}

func (f Forecast) At() time.Time {
	return f.at
}

func (f Forecast) Temperature() *float64 {
	return f.temperature
}

func (f Forecast) Humidity() *float64 {
	return f.humidity
}

func (f Forecast) RainProbability() *float64 {
	return f.rainProbability
}
