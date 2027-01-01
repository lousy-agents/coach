// Package app holds what a user can do with the cellar.
package app

import (
	"fmt"

	"example.com/cellar/internal/domain"
)

// StockStore keeps the stock between two commands.
type StockStore interface {
	Load() (domain.Stock, error)
	Save(domain.Stock) error
}

// Cellar answers questions about the stock and takes bottles out of it.
type Cellar struct {
	store StockStore
}

func NewCellar(store StockStore) *Cellar {
	return &Cellar{store: store}
}

// List returns the wines by SKU: all of them, or those of one shelf.
func (c *Cellar) List(shelf string) ([]domain.Wine, error) {
	stock, err := c.store.Load()
	if err != nil {
		return nil, err
	}
	wines := stock.BySKU()
	if shelf == "" {
		return wines, nil
	}
	if _, err := stock.Shelf(shelf); err != nil {
		return nil, err
	}
	var onShelf []domain.Wine
	for _, w := range wines {
		code, err := domain.ShelfCode(w.SKU)
		if err != nil {
			return nil, err
		}
		if code == shelf {
			onShelf = append(onShelf, w)
		}
	}
	return onShelf, nil
}

// Take removes n bottles and returns the wine with what is left of it.
func (c *Cellar) Take(sku string, n int) (domain.Wine, error) {
	stock, err := c.store.Load()
	if err != nil {
		return domain.Wine{}, err
	}
	left, wine, err := domain.Take(stock, sku, n)
	if err != nil {
		return domain.Wine{}, err
	}
	if err := c.store.Save(left); err != nil {
		return domain.Wine{}, fmt.Errorf("keep the new stock: %w", err)
	}
	return wine, nil
}
