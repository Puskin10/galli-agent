package framework

import (
	"context"

	"github.com/Puskin10/Galli-Agent/backend/internal/decisionengine/models"
	"github.com/Puskin10/Galli-Agent/backend/internal/delivery"
)

type AgentContext struct {
	Context             context.Context
	Delivery            delivery.Delivery
	DecisionEngineState models.DecisionEngineState
}
