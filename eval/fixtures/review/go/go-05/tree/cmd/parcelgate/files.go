package main

import (
	"encoding/json"
	"fmt"
	"os"

	"example.com/parcelgate/internal/domain"
)

// loadShipments reads open shipments grouped by the account that owns them.
func loadShipments(path string) ([]domain.Shipment, error) {
	if path == "" {
		return nil, nil
	}
	byOwner, err := readJSON[map[string][]domain.Shipment](path)
	if err != nil {
		return nil, err
	}
	var shipments []domain.Shipment
	for owner, list := range byOwner {
		for _, sh := range list {
			sh.Owner = owner
			shipments = append(shipments, sh)
		}
	}
	return shipments, nil
}

func readJSON[T any](path string) (T, error) {
	var value T
	body, err := os.ReadFile(path)
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(body, &value); err != nil {
		return value, fmt.Errorf("%s: %w", path, err)
	}
	return value, nil
}
