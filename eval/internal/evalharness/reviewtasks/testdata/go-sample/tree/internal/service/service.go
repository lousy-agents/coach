package service

import "example.com/parcels/internal/store"

// Find gives the parcel with the id.
func Find(id string) (store.Parcel, error) {
	return store.Load(id)
}
