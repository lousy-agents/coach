package app

import (
	"context"

	"example.com/parcelgate/internal/archive"
	"example.com/parcelgate/internal/domain"
)

const historyLimit = 100

// History returns the last archived shipments of owner with a carrier, the
// newest first. Without an archive there are none.
func (s *Service) History(ctx context.Context, owner, carrier string) ([]domain.Shipment, error) {
	if !domain.ValidCarrier(carrier) {
		return nil, domain.ErrNotFound
	}
	if s.past == nil {
		return []domain.Shipment{}, nil
	}
	shipments, err := archive.History(ctx, s.past, owner, carrier, historyLimit)
	if err != nil {
		return nil, storeError("read history", err)
	}
	return shipments, nil
}
