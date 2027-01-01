// Package app holds what a caller can do with shipments.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"example.com/parcelgate/internal/archive"
	"example.com/parcelgate/internal/domain"
)

// OpenStore holds the shipments that are on their way. Get returns
// domain.ErrNotFound for an id that it does not have.
type OpenStore interface {
	Get(ctx context.Context, id string) (domain.Shipment, error)
}

// Service answers for one caller at a time; owner is always that caller.
type Service struct {
	open OpenStore
	past *sql.DB
}

// New returns a service. past may be nil: then there is no archive.
func New(open OpenStore, past *sql.DB) *Service {
	return &Service{open: open, past: past}
}

// Shipment returns a shipment of owner, open or archived.
func (s *Service) Shipment(ctx context.Context, owner, id string) (domain.Shipment, error) {
	if !domain.ValidID(id) {
		return domain.Shipment{}, domain.ErrNotFound
	}
	sh, err := s.open.Get(ctx, id)
	if errors.Is(err, domain.ErrNotFound) && s.past != nil {
		sh, err = archive.Find(ctx, s.past, id)
	}
	if err != nil {
		return domain.Shipment{}, storeError("get shipment", err)
	}
	if sh.Owner != owner {
		return domain.Shipment{}, domain.ErrNotFound
	}
	return sh, nil
}

// storeError keeps "not found" apart from a store that could not answer.
func storeError(action string, err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrNotFound
	}
	return fmt.Errorf("%s: %w: %w", action, domain.ErrUnavailable, err)
}
