package store

import (
	"context"
	"database/sql"
)

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// takeCounter reserves n consecutive values and returns the last one.
// The first call starts at start; later calls continue from the stored value.
func takeCounter(ctx context.Context, q queryer, name string, start, n int64) (int64, error) {
	var last int64
	err := q.QueryRowContext(ctx, `INSERT INTO counters (name, value) VALUES (?, ?)
		ON CONFLICT(name) DO UPDATE SET value = value + ?
		RETURNING value`, name, start+n-1, n).Scan(&last)
	return last, err
}

// SetCounter sets the next value to be handed out, used by demo seeds.
func (s *Store) SetCounter(ctx context.Context, name string, next int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO counters (name, value) VALUES (?, ?)
		ON CONFLICT(name) DO UPDATE SET value = excluded.value`, name, next-1)
	return err
}
