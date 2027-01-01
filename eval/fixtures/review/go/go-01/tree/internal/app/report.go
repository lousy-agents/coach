package app

import (
	"context"
	"fmt"

	"example.com/stockroom/internal/domain"
)

// Inventory names every object of a local copy.
type Inventory interface {
	Objects(ctx context.Context) ([]domain.Object, error)
}

// Report summarizes what an inventory holds.
func Report(ctx context.Context, inv Inventory) (domain.Summary, error) {
	objects, err := inv.Objects(ctx)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("take inventory: %w", err)
	}
	return domain.Summarize(objects), nil
}
