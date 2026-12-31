package store

import "errors"

// ErrUnknown is returned for an id that the store does not have.
var ErrUnknown = errors.New("unknown parcel")

// Parcel is one stored parcel.
type Parcel struct {
	ID     string
	Weight int
}

// Load reads one parcel.
func Load(id string) (Parcel, error) {
	if id != "p-1" {
		return Parcel{}, ErrUnknown
	}
	return Parcel{ID: id, Weight: 7}, nil
}
