// Package archive reads the delivered shipments of earlier years. It has only
// the city of a recipient; the rest of the address is not kept.
package archive

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"example.com/parcelgate/internal/domain"
)

const columns = "id, owner, carrier, city, weight_grams, created_at, delivered_at"

// Find returns the shipment with the given id, whoever owns it, or
// domain.ErrNotFound.
func Find(ctx context.Context, db *sql.DB, id string) (domain.Shipment, error) {
	row := db.QueryRowContext(ctx, "SELECT "+columns+" FROM shipments WHERE id = ?", id)
	sh, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Shipment{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Shipment{}, fmt.Errorf("find %s in the archive: %w", id, err)
	}
	return sh, nil
}

// History returns the last shipments of one owner with one carrier, the
// newest first and at most limit of them.
func History(ctx context.Context, db *sql.DB, owner, carrier string, limit int) (_ []domain.Shipment, err error) {
	rows, err := db.QueryContext(ctx,
		"SELECT "+columns+" FROM shipments WHERE owner = ? AND carrier = ? ORDER BY delivered_at DESC, id LIMIT ?",
		owner, carrier, limit)
	if err != nil {
		return nil, fmt.Errorf("history of %s: %w", carrier, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	shipments := []domain.Shipment{}
	for rows.Next() {
		sh, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("history of %s: %w", carrier, err)
		}
		shipments = append(shipments, sh)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("history of %s: %w", carrier, err)
	}
	return shipments, nil
}

func scan(row interface{ Scan(...any) error }) (domain.Shipment, error) {
	var r domain.Shipment
	err := row.Scan(&r.ID, &r.Owner, &r.Carrier, &r.To.City, &r.WeightGrams, &r.CreatedAt, &r.DeliveredAt)
	return r, err
}
