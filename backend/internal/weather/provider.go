package weather

import (
	"context"

	"github.com/Puskin10/Galli-Agent/backend/internal/location"
)

type Provider interface {
	GetCurrentWeather(
		ctx context.Context,
		location location.Location,
	) (CurrentWeather, error)
}
