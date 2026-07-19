package models

import fulfillment "github.com/Puskin10/Galli-Agent/backend/internal/fulfillment"

type FulfillmentAnalysis struct {
	SelectedCandidate fulfillment.Candidate
	Candidates        []fulfillment.Candidate
	ConfidenceScore   int
	Reason            string
}
