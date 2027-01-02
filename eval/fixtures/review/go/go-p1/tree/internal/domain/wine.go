package domain

import (
	"fmt"
	"strings"
)

// NoVintage marks a wine blended from several years.
const NoVintage = "NV"

// Wine is one line of the stock list.
type Wine struct {
	SKU     string
	Name    string
	Vintage string
	Count   int
}

// ShelfCode returns the shelf that a SKU belongs to: RED-0001 lies on RED.
func ShelfCode(sku string) (string, error) {
	shelf, number, found := strings.Cut(sku, "-")
	if !found || !isCode(shelf) || !isCode(number) {
		return "", fmt.Errorf("%q is not a SKU: want a shelf code, a dash and a number, such as RED-0001", sku)
	}
	return shelf, nil
}

func isCode(s string) bool {
	if s == "" || len(s) > 12 {
		return false
	}
	for _, r := range s {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
