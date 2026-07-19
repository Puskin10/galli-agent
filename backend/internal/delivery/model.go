package delivery

import "github.com/Puskin10/Galli-Agent/backend/internal/location"

type Delivery struct {
	ID          string
	Pickup      location.Location
	Destination location.Location
}
