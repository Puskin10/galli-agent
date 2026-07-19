package models

import "github.com/Puskin10/Galli-Agent/backend/internal/weather"

type WeatherAnalysis struct {
	Weather         weather.CurrentWeather
	RiskScore       int
	ConfidenceScore int
	Reason          string
}
