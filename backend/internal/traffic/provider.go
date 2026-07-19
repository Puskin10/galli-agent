package traffic

import (
	"context"

	"github.com/Puskin10/Galli-Agent/backend/internal/spatial/routing"
)

type Provider interface {
	GetCurrentTraffic(
		ctx context.Context,
		points []routing.RoutePoint,
	) ([]CurrentTraffic, error)
}
