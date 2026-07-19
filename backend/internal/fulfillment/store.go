package fulfillment

import "github.com/Puskin10/Galli-Agent/backend/internal/location"

type Store struct {
	ID             string
	Name           string
	Address        string
	Location       location.Location
	InventoryScore float64
	Rating         float64
	Active         bool
}
