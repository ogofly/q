package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

type Template struct {
	Scope     string  `json:"scope"`
	Common    []Field `json:"common"`
	Recent    []Field `json:"recent"`
	UpdatedAt int64   `json:"updatedAt"`
}

func NewObjectScope(kind, category string) string {
	return "new:" + kind + ":" + category
}

func RecordScope(kind, category, title string) string {
	return "rec:" + kind + ":" + category + ":" + title
}

func (s *Store) Template(ctx context.Context, scope string) (Template, error) {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return Template{Common: []Field{}, Recent: []Field{}}, nil
	}
	var commonJSON, recentJSON string
	var updatedAt int64
	err := s.db.QueryRowContext(ctx, `SELECT common, recent, updated_at FROM templates WHERE scope = ?`, scope).
		Scan(&commonJSON, &recentJSON, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Template{Scope: scope, Common: []Field{}, Recent: []Field{}}, nil
	}
	if err != nil {
		return Template{}, err
	}
	t := Template{Scope: scope, UpdatedAt: updatedAt}
	if err := json.Unmarshal([]byte(commonJSON), &t.Common); err != nil {
		return Template{}, err
	}
	if err := json.Unmarshal([]byte(recentJSON), &t.Recent); err != nil {
		return Template{}, err
	}
	return t, nil
}

// SaveTemplate sets the common and/or recent fields. A nil slice means "leave
// unchanged"; an empty slice clears it.
func (s *Store) SaveTemplate(ctx context.Context, scope string, common, recent *[]Field) (Template, error) {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return Template{}, BadRequest{"缺少模板范围"}
	}
	if len(scope) > 300 {
		return Template{}, BadRequest{"模板范围过长"}
	}
	current, err := s.Template(ctx, scope)
	if err != nil {
		return Template{}, err
	}
	if common != nil {
		current.Common = normalizeFields(*common)
	}
	if recent != nil {
		current.Recent = normalizeFields(*recent)
	}
	commonJSON, err := json.Marshal(current.Common)
	if err != nil {
		return Template{}, err
	}
	recentJSON, err := json.Marshal(current.Recent)
	if err != nil {
		return Template{}, err
	}
	now := nowMS()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO templates (scope, common, recent, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(scope) DO UPDATE SET common = excluded.common, recent = excluded.recent, updated_at = excluded.updated_at`,
		scope, string(commonJSON), string(recentJSON), now); err != nil {
		return Template{}, err
	}
	current.UpdatedAt = now
	return current, nil
}

func normalizeFields(in []Field) []Field {
	out := make([]Field, 0, len(in))
	seen := map[string]bool{}
	for _, f := range in {
		f.Key = strings.TrimSpace(f.Key)
		if f.Key == "" || seen[f.Key] {
			continue
		}
		seen[f.Key] = true
		out = append(out, f)
	}
	return out
}

// updateRecentTemplate replaces the recent fields for a scope. Called on save
// with named fields only; photo-only records do not clear it.
func updateRecentTemplate(ctx context.Context, tx *sql.Tx, scope string, fields []Field) error {
	if scope == "" || len(fields) == 0 {
		return nil
	}
	recentJSON, err := json.Marshal(normalizeFields(fields))
	if err != nil {
		return err
	}
	now := nowMS()
	_, err = tx.ExecContext(ctx, `INSERT INTO templates (scope, recent, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(scope) DO UPDATE SET recent = excluded.recent, updated_at = excluded.updated_at`,
		scope, string(recentJSON), now)
	return err
}
