package models

import "github.com/Puskin10/Galli-Agent/backend/internal/spatial/routing"

type DecisionEngineState struct {
	Route                      routing.Route
	FulfillmentAnalysis        FulfillmentAnalysis
	RouteAnalysis              RouteAnalysis
	WeatherAnalysis            WeatherAnalysis
	TrafficAnalysis            TrafficAnalysis
	RiskAnalysis               RiskAnalysis
	PartnerAnalysis            PartnerAnalysis
	DeliveryIntelligenceReport DeliveryIntelligenceReport
}
