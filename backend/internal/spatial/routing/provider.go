package routing

import (
	"context"

	"github.com/Puskin10/Galli-Agent/backend/internal/location"
)

type RoutingProvider interface {
	CalculateRoute(
		ctx context.Context,
		pickup location.Location,
		destination location.Location,
	) (Route, error)
}
