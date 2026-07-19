package models

import traffic "github.com/Puskin10/Galli-Agent/backend/internal/traffic"

type TrafficAnalysis struct {
	Traffic         []traffic.CurrentTraffic
	CongestionLevel int
	RiskScore       int
	ConfidenceScore int
	Reason          string
}
