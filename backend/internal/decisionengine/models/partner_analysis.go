package models

import "github.com/Puskin10/Galli-Agent/backend/internal/partner"

type PartnerAnalysis struct {
	RecommendedPartner partner.Partner
	ConfidenceScore    int
	Reason             string
}
