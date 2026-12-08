package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

type Field struct {
	Key   string `json:"key"`
	Color string `json:"color,omitempty"`
}

type Category struct {
	Name          string   `json:"name"`
	Kind          string   `json:"kind"`
	DefaultFields []Field  `json:"defaultFields"`
	RecordTypes   []string `json:"recordTypes"`
	Common        bool     `json:"common"`
	LastUsedAt    int64    `json:"lastUsedAt"`
}

func (s *Store) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, kind, default_fields, record_types, common, last_used_at
		FROM categories ORDER BY common DESC, last_used_at DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		var fieldsJSON, typesJSON string
		if err := rows.Scan(&c.Name, &c.Kind, &fieldsJSON, &typesJSON, &c.Common, &c.LastUsedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(fieldsJSON), &c.DefaultFields); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(typesJSON), &c.RecordTypes); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) SaveCategory(ctx context.Context, c Category) (Category, error) {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return Category{}, BadRequest{"分类名称不能为空"}
	}
	if c.Kind != "" {
		if err := checkKind(c.Kind); err != nil {
			return Category{}, err
		}
	}
	for _, f := range c.DefaultFields {
		if f.Key == "" {
			return Category{}, BadRequest{"默认字段名称不能为空"}
		}
		if f.Color != "" && !hexColor.MatchString(f.Color) {
			return Category{}, BadRequest{"颜色格式应为 #RRGGBB"}
		}
	}
	fieldsJSON, err := json.Marshal(nonNil(c.DefaultFields))
	if err != nil {
		return Category{}, err
	}
	typesJSON, err := json.Marshal(nonNilStrings(c.RecordTypes))
	if err != nil {
		return Category{}, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO categories
		(name, kind, default_fields, record_types, common, last_used_at, created_at)
		VALUES (?, ?, ?, ?, ?, 0, ?)
		ON CONFLICT(name) DO UPDATE SET
			kind = excluded.kind,
			default_fields = excluded.default_fields,
			record_types = excluded.record_types,
			common = excluded.common`,
		c.Name, c.Kind, string(fieldsJSON), string(typesJSON), boolInt(c.Common), nowMS())
	if err != nil {
		return Category{}, err
	}
	return s.category(ctx, c.Name)
}

func (s *Store) SetCategoryCommon(ctx context.Context, name string, common bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE categories SET common = ? WHERE name = ?`, boolInt(common), name)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) category(ctx context.Context, name string) (Category, error) {
	var c Category
	var fieldsJSON, typesJSON string
	err := s.db.QueryRowContext(ctx, `SELECT name, kind, default_fields, record_types, common, last_used_at
		FROM categories WHERE name = ?`, name).
		Scan(&c.Name, &c.Kind, &fieldsJSON, &typesJSON, &c.Common, &c.LastUsedAt)
	if err != nil {
		return Category{}, err
	}
	if err := json.Unmarshal([]byte(fieldsJSON), &c.DefaultFields); err != nil {
		return Category{}, err
	}
	if err := json.Unmarshal([]byte(typesJSON), &c.RecordTypes); err != nil {
		return Category{}, err
	}
	return c, nil
}

// touchCategory records use of a category without overwriting its settings.
func touchCategory(ctx context.Context, tx *sql.Tx, name string) error {
	if name == "" {
		return nil
	}
	now := nowMS()
	_, err := tx.ExecContext(ctx, `INSERT INTO categories (name, created_at, last_used_at) VALUES (?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET last_used_at = excluded.last_used_at`, name, now, now)
	return err
}

func nonNil[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
