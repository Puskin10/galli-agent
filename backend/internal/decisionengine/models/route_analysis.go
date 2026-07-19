package models

import "github.com/Puskin10/Galli-Agent/backend/internal/spatial/routing"

type RouteAnalysis struct {
	Route           routing.Route
	RouteComplexity string
	ConfidenceScore int
	Reason          string
}
