package reg

var skipReasonMeanings = map[string]string{
	"system_disabled":               "The irrigation system was disabled",
	"raining":                       "The rain sensor detected rain",
	"above_max_threshold":           "Soil moisture was above 60 %, so no water was needed",
	"model_not_estimated":           "Soil moisture was between 40 % and 60 % and the drying model decided that it could wait",
	"prediction_error":              "The drying model failed and the conditions for a safety watering were not met",
	"is_night_range":                "Soil moisture was between 40 % and 60 % at night (23:00 to 09:00), when only drier zones are watered",
	"prediction_pending_validation": "The result of the previous watering decided by the model was still being checked",
	"soil_measure_unavailable":      "The sensor had no valid readings and the conditions for a safety watering were not met",
	"soil_measure_suspicious":       "The sensor reading was not credible and the conditions for a safety watering were not met",
	"zone_recently_executed_by_model": "The zone was watered less than 2 hours before. " +
		"Despite its name, it counts any watering, not only the ones decided by the model",
}

func (s SkippedWatering) Meaning() string {
	return skipReasonMeanings[s.reason]
}
