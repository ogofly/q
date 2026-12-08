package store

import (
	"context"
	"database/sql"
	"errors"
)

type ObjectRef struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Category string `json:"category"`
	Name     string `json:"name"`
	TagID    string `json:"tagId"`
	Closed   bool   `json:"closed"`
}

type Pin struct {
	Key            string `json:"key"`
	Value          string `json:"value"`
	SourceRecordID string `json:"sourceRecordId,omitempty"`
}

func orderedPair(a, b string) (string, string) {
	if a > b {
		return b, a
	}
	return a, b
}

func relateTx(ctx context.Context, tx *sql.Tx, a, b string) error {
	if a == b {
		return BadRequest{"不能关联自身"}
	}
	lo, hi := orderedPair(a, b)
	for _, id := range []string{lo, hi} {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE id = ?`, id).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrObjectNotFound
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO relations (a, b, created_at) VALUES (?, ?, ?)`, lo, hi, nowMS())
	return err
}

func (s *Store) RelateObjects(ctx context.Context, a, b string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := relateTx(ctx, tx, a, b); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UnrelateObjects(ctx context.Context, a, b string) error {
	lo, hi := orderedPair(a, b)
	res, err := s.db.ExecContext(ctx, `DELETE FROM relations WHERE a = ? AND b = ?`, lo, hi)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("关联不存在")
	}
	return nil
}

func (s *Store) relatedObjects(ctx context.Context, id string) ([]ObjectRef, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT o.id, o.kind, o.category, o.name, coalesce(o.tag_id, ''), o.closed
		FROM relations r
		JOIN objects o ON o.id = CASE WHEN r.a = ? THEN r.b ELSE r.a END
		WHERE r.a = ? OR r.b = ?
		ORDER BY o.name`, id, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var refs []ObjectRef
	for rows.Next() {
		var ref ObjectRef
		if err := rows.Scan(&ref.ID, &ref.Kind, &ref.Category, &ref.Name, &ref.TagID, &ref.Closed); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, rows.Err()
}

func (s *Store) objectPins(ctx context.Context, id string) ([]Pin, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT k, v, coalesce(source_record_id, '') FROM object_pins WHERE object_id = ? ORDER BY pos`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pins []Pin
	for rows.Next() {
		var p Pin
		if err := rows.Scan(&p.Key, &p.Value, &p.SourceRecordID); err != nil {
			return nil, err
		}
		pins = append(pins, p)
	}
	return pins, rows.Err()
}

func (s *Store) ReplacePins(ctx context.Context, id, userID string, pins []Pin) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE id = ?`, id).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return ErrObjectNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM object_pins WHERE object_id = ?`, id); err != nil {
		return err
	}
	for i, p := range pins {
		if p.Key == "" || p.Value == "" {
			return BadRequest{"关键信息需要名称和内容"}
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO object_pins (object_id, pos, k, v, source_record_id)
			VALUES (?, ?, ?, ?, NULLIF(?, ''))`, id, i, p.Key, p.Value, p.SourceRecordID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE objects SET updated_by = ?, updated_at = ? WHERE id = ?`, userID, nowMS(), id); err != nil {
		return err
	}
	return tx.Commit()
}
