package domain

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// Stock is everything the cellar holds.
type Stock struct {
	Shelves []Shelf
	Wines   []Wine
}

// ErrUnknownShelf is returned for a shelf code the cellar does not have.
var ErrUnknownShelf = errors.New("no such shelf")

// Shelf finds a shelf by its code.
func (s Stock) Shelf(code string) (Shelf, error) {
	i := slices.IndexFunc(s.Shelves, func(sh Shelf) bool { return sh.Code == code })
	if i < 0 {
		return Shelf{}, fmt.Errorf("%w: %s", ErrUnknownShelf, code)
	}
	return s.Shelves[i], nil
}

// BySKU returns the wines ordered by SKU.
func (s Stock) BySKU() []Wine {
	return slices.SortedFunc(slices.Values(s.Wines), func(a, b Wine) int {
		return cmp.Compare(a.SKU, b.SKU)
	})
}

// Validate checks that the list is consistent. It does not check the limits:
// a shelf whose limit was lowered may be too full until bottles are taken out.
func (s Stock) Validate() error {
	shelves := make(map[string]bool, len(s.Shelves))
	for _, sh := range s.Shelves {
		if !isCode(sh.Code) || sh.Limit < 0 {
			return fmt.Errorf("shelf %q with limit %d is not valid", sh.Code, sh.Limit)
		}
		if shelves[sh.Code] {
			return fmt.Errorf("shelf %s is listed twice", sh.Code)
		}
		shelves[sh.Code] = true
	}
	return validateWines(s.Wines, shelves)
}

func validateWines(wines []Wine, shelves map[string]bool) error {
	seen := make(map[string]bool, len(wines))
	for _, w := range wines {
		code, err := ShelfCode(w.SKU)
		if err != nil {
			return err
		}
		switch {
		case !shelves[code]:
			return fmt.Errorf("wine %s: %w: %s", w.SKU, ErrUnknownShelf, code)
		case seen[w.SKU]:
			return fmt.Errorf("wine %s is listed twice", w.SKU)
		case w.Count < 0:
			return fmt.Errorf("wine %s has a count of %d", w.SKU, w.Count)
		}
		seen[w.SKU] = true
	}
	return nil
}
