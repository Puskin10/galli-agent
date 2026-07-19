package routing

import (
	"context"

	"github.com/Puskin10/Galli-Agent/backend/internal/location"
)

type Service struct {
	provider RoutingProvider
}

func NewService(provider RoutingProvider) *Service {
	return &Service{
		provider: provider,
	}
}

func (s *Service) CalculateRoute(
	ctx context.Context,
	pickup location.Location,
	destination location.Location,
) (Route, error) {

	return s.provider.CalculateRoute(
		ctx,
		pickup,
		destination,
	)
}
