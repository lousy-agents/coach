package domain

import (
	"errors"
	"fmt"
	"slices"
)

var (
	ErrUnknownWine      = errors.New("no such wine")
	ErrNotEnoughBottles = errors.New("not enough bottles")
)

// Take returns the stock without n bottles of a wine, and that wine as it is
// afterwards. A wine whose last bottle is gone stays on the list with a count of 0.
func Take(stock Stock, sku string, n int) (Stock, Wine, error) {
	if n < 1 {
		return Stock{}, Wine{}, fmt.Errorf("cannot take %d bottles", n)
	}
	i := slices.IndexFunc(stock.Wines, func(w Wine) bool { return w.SKU == sku })
	if i < 0 {
		return Stock{}, Wine{}, fmt.Errorf("%w: %s", ErrUnknownWine, sku)
	}
	wine := stock.Wines[i]
	if wine.Count < n {
		return Stock{}, Wine{}, fmt.Errorf("%w: %d of %s left, %d wanted", ErrNotEnoughBottles, wine.Count, sku, n)
	}
	wine.Count -= n

	left := Stock{Shelves: slices.Clone(stock.Shelves), Wines: slices.Clone(stock.Wines)}
	left.Wines[i] = wine
	return left, wine, nil
}
