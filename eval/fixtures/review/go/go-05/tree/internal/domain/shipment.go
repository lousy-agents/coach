// Package domain holds the shipments and their rules.
package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	// ErrNotFound also stands for a shipment of somebody else, so that a caller
	// cannot find out which ids exist.
	ErrNotFound = errors.New("not found")
	// ErrUnavailable means that a store could not answer.
	ErrUnavailable = errors.New("temporarily unavailable")
)

// Address is where a parcel goes.
type Address struct {
	Name       string `json:"name,omitempty"`
	Street     string `json:"street,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	City       string `json:"city"`
}

// Shipment is one parcel on its way, or one that has arrived. Its JSON form is
// what the owner sees.
type Shipment struct {
	ID          string    `json:"id"`
	Owner       string    `json:"-"`
	Carrier     string    `json:"carrier"`
	To          Address   `json:"to"`
	WeightGrams int       `json:"weight_grams"`
	CreatedAt   time.Time `json:"created_at"`
	DeliveredAt time.Time `json:"delivered_at,omitzero"` // zero while open
}

const idPrefix = "shp_"

// ValidID reports whether s has the form of a shipment id. Such an id is safe
// in a URL and in a file name.
func ValidID(s string) bool {
	rest, ok := strings.CutPrefix(s, idPrefix)
	return ok && len(rest) >= 4 && len(rest) <= 40 && onlyLowerAndDigits(rest)
}

// ValidCarrier reports whether s has the form of a carrier name.
func ValidCarrier(s string) bool {
	return s != "" && len(s) <= 32 && onlyLowerAndDigits(s)
}

func onlyLowerAndDigits(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
