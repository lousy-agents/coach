// Package store keeps the open shipments in memory.
package store

import (
	"context"
	"fmt"
	"sync"

	"example.com/parcelgate/internal/domain"
)

// Store is safe for concurrent use.
type Store struct {
	mu   sync.RWMutex
	byID map[string]domain.Shipment
}

// New returns a store that holds the given shipments.
func New(open ...domain.Shipment) (*Store, error) {
	byID := make(map[string]domain.Shipment, len(open))
	for _, sh := range open {
		if !domain.ValidID(sh.ID) || sh.Owner == "" {
			return nil, fmt.Errorf("shipment %q of %q is not valid", sh.ID, sh.Owner)
		}
		if _, taken := byID[sh.ID]; taken {
			return nil, fmt.Errorf("shipment %s is listed twice", sh.ID)
		}
		byID[sh.ID] = sh
	}
	return &Store{byID: byID}, nil
}

// Get returns the shipment or domain.ErrNotFound.
func (s *Store) Get(ctx context.Context, id string) (domain.Shipment, error) {
	if err := ctx.Err(); err != nil {
		return domain.Shipment{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sh, ok := s.byID[id]
	if !ok {
		return domain.Shipment{}, domain.ErrNotFound
	}
	return sh, nil
}
