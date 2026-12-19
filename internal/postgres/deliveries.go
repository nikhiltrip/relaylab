// Package postgres implements durable delivery intake. It never sends webhooks.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("delivery or destination not found")
	ErrConflict = errors.New("key already used with different content")
)

type Store struct {
	Pool *pgxpool.Pool
}

type Delivery struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

// Enqueue returns the persisted delivery and whether this call created it.
func (s Store) Enqueue(ctx context.Context, tenant, key, destination string, payload json.RawMessage) (Delivery, bool, error) {
	var d Delivery
	err := s.Pool.QueryRow(ctx, `
		INSERT INTO deliveries (tenant_id, destination_id, idempotency_key, payload)
		SELECT tenant_id, id, $3, $4::jsonb FROM destinations
		WHERE tenant_id = $1 AND id = $2 AND enabled
		ON CONFLICT (tenant_id, idempotency_key) DO NOTHING
		RETURNING id::text, state`, tenant, destination, key, payload).Scan(&d.ID, &d.State)
	if err == nil {
		return d, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Delivery{}, false, err
	}

	// A concurrent insert may have committed while our statement waited.
	// A new statement sees it under Read Committed. Intake rows are retained.
	var matches bool
	err = s.Pool.QueryRow(ctx, `
		SELECT id::text, state, destination_id = $3 AND payload = $4::jsonb
		FROM deliveries WHERE tenant_id = $1 AND idempotency_key = $2`,
		tenant, key, destination, payload).Scan(&d.ID, &d.State, &matches)
	if errors.Is(err, pgx.ErrNoRows) {
		return Delivery{}, false, ErrNotFound
	}
	if err != nil {
		return Delivery{}, false, err
	}
	if !matches {
		return Delivery{}, false, ErrConflict
	}
	return d, false, nil
}

func (s Store) Get(ctx context.Context, tenant, id string) (Delivery, error) {
	var d Delivery
	err := s.Pool.QueryRow(ctx, `
		SELECT id::text, state FROM deliveries WHERE tenant_id = $1 AND id = $2`,
		tenant, id).Scan(&d.ID, &d.State)
	if errors.Is(err, pgx.ErrNoRows) {
		return Delivery{}, ErrNotFound
	}
	return d, err
}
