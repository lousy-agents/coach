// Package stockfile keeps the stock in a JSON file.
package stockfile

import (
	"bytes"
	"encoding/json"
	"fmt"

	"example.com/cellar/internal/domain"
)

type document struct {
	Shelves []shelfEntry `json:"shelves"`
	Wines   []wineEntry  `json:"wines"`
}

type shelfEntry struct {
	Code  string `json:"code"`
	Limit int    `json:"limit"`
}

type wineEntry struct {
	SKU     string `json:"sku"`
	Name    string `json:"name"`
	Vintage string `json:"vintage"`
	Count   int    `json:"count"`
}

func encode(stock domain.Stock) ([]byte, error) {
	doc := document{Shelves: []shelfEntry{}, Wines: []wineEntry{}}
	for _, s := range stock.Shelves {
		doc.Shelves = append(doc.Shelves, shelfEntry(s))
	}
	for _, w := range stock.BySKU() {
		doc.Wines = append(doc.Wines, wineEntry(w))
	}
	body, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode stock: %w", err)
	}
	return append(body, '\n'), nil
}

func decode(body []byte) (domain.Stock, error) {
	var doc document
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return domain.Stock{}, err
	}
	if dec.More() {
		return domain.Stock{}, fmt.Errorf("unexpected data after the stock")
	}
	var stock domain.Stock
	for _, s := range doc.Shelves {
		stock.Shelves = append(stock.Shelves, domain.Shelf(s))
	}
	for _, w := range doc.Wines {
		stock.Wines = append(stock.Wines, domain.Wine(w))
	}
	return stock, stock.Validate()
}
