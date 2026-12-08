package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrObjectNotFound = errors.New("对象不存在")
	ErrTagTaken       = errors.New("标签已被其他对象使用")
)

// BadRequest marks input that the user can fix.
type BadRequest struct{ Msg string }

func (e BadRequest) Error() string { return e.Msg }

var (
	hexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	tagID    = regexp.MustCompile(`^T\d{5}$`)
)

type KV struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Color string `json:"color,omitempty"`
}

type Object struct {
	ID        string      `json:"id"`
	Kind      string      `json:"kind"`
	Category  string      `json:"category"`
	Name      string      `json:"name"`
	TagID     string      `json:"tagId"`
	Closed    bool        `json:"closed"`
	CreatedBy string      `json:"createdBy"`
	CreatedAt int64       `json:"createdAt"`
	UpdatedBy string      `json:"updatedBy"`
	UpdatedAt int64       `json:"updatedAt"`
	KV        []KV        `json:"kv,omitempty"`
	Pins      []Pin       `json:"pins,omitempty"`
	Related   []ObjectRef `json:"related,omitempty"`
	Watchers  []string    `json:"watchers,omitempty"`
	Matched   []string    `json:"matched,omitempty"`
}

type ObjectInput struct {
	Kind     string
	Category string
	Name     string
	TagID    string
	KV       []KV
	UserID   string
}

type ObjectPatch struct {
	Kind     *string `json:"kind"`
	Category *string `json:"category"`
	Name     *string `json:"name"`
	TagID    *string `json:"tagId"`
	Closed   *bool   `json:"closed"`
	KV       *[]KV   `json:"kv"`
}

func (s *Store) CreateObject(ctx context.Context, in ObjectInput) (Object, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Object{}, err
	}
	defer tx.Rollback()
	id, err := createObjectTx(ctx, tx, in)
	if err != nil {
		return Object{}, err
	}
	if err := tx.Commit(); err != nil {
		return Object{}, err
	}
	return s.GetObject(ctx, id)
}

// createObjectTx validates and inserts an object inside an existing transaction.
func createObjectTx(ctx context.Context, tx *sql.Tx, in ObjectInput) (string, error) {
	if in.Kind == "" {
		in.Kind = "unknown"
	}
	if err := checkKind(in.Kind); err != nil {
		return "", err
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Category = strings.TrimSpace(in.Category)
	kv, err := normalizeKV(in.KV)
	if err != nil {
		return "", err
	}
	if in.TagID != "" {
		if !tagID.MatchString(in.TagID) {
			return "", BadRequest{"标签格式应为 T 加 5 位数字"}
		}
		var used int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE tag_id = ?`, in.TagID).Scan(&used); err != nil {
			return "", err
		}
		if used > 0 {
			return "", ErrTagTaken
		}
	}
	id, err := nextObjectID(ctx, tx, in.Kind)
	if err != nil {
		return "", err
	}
	now := nowMS()
	if _, err := tx.ExecContext(ctx, `INSERT INTO objects
		(id, kind, category, name, tag_id, closed, created_by, created_at, updated_by, updated_at)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), 0, ?, ?, ?, ?)`,
		id, in.Kind, in.Category, in.Name, in.TagID, in.UserID, now, in.UserID, now); err != nil {
		if isUniqueTagError(err) {
			return "", ErrTagTaken
		}
		return "", err
	}
	if err := insertObjectKV(ctx, tx, id, kv); err != nil {
		return "", err
	}
	if err := touchCategory(ctx, tx, in.Category); err != nil {
		return "", err
	}
	var fields []Field
	for _, row := range kv {
		if row.Key != "" {
			fields = append(fields, Field{Key: row.Key, Color: row.Color})
		}
	}
	if err := updateRecentTemplate(ctx, tx, NewObjectScope(in.Kind, in.Category), fields); err != nil {
		return "", err
	}
	if in.Kind == "case" {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO watches (object_id, user_id, created_at) VALUES (?, ?, ?)`,
			id, in.UserID, now); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (s *Store) GetObject(ctx context.Context, id string) (Object, error) {
	o, err := scanObject(s.db.QueryRowContext(ctx, `SELECT `+objectColumns+` FROM objects WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Object{}, ErrObjectNotFound
	}
	if err != nil {
		return Object{}, err
	}
	o.KV, err = s.loadObjectKV(ctx, id)
	if err != nil {
		return Object{}, err
	}
	if o.Pins, err = s.objectPins(ctx, id); err != nil {
		return Object{}, err
	}
	if o.Related, err = s.relatedObjects(ctx, id); err != nil {
		return Object{}, err
	}
	if o.Watchers, err = s.watchers(ctx, id); err != nil {
		return Object{}, err
	}
	return o, nil
}

func (s *Store) ListObjects(ctx context.Context, kind, category string) ([]Object, error) {
	query := `SELECT ` + objectColumns + ` FROM objects WHERE 1 = 1`
	var args []any
	if kind != "" {
		query += ` AND kind = ?`
		args = append(args, kind)
	}
	if category != "" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	query += ` ORDER BY updated_at DESC LIMIT 200`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var objects []Object
	for rows.Next() {
		o, err := scanObject(rows)
		if err != nil {
			return nil, err
		}
		objects = append(objects, o)
	}
	return objects, rows.Err()
}

func (s *Store) UpdateObject(ctx context.Context, id, userID string, p ObjectPatch) (Object, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Object{}, err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE id = ?`, id).Scan(&exists); err != nil {
		return Object{}, err
	}
	if exists == 0 {
		return Object{}, ErrObjectNotFound
	}

	sets := []string{}
	args := []any{}
	if p.Kind != nil {
		if err := checkKind(*p.Kind); err != nil {
			return Object{}, err
		}
		sets = append(sets, "kind = ?")
		args = append(args, *p.Kind)
	}
	if p.Category != nil {
		sets = append(sets, "category = ?")
		args = append(args, strings.TrimSpace(*p.Category))
	}
	if p.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, strings.TrimSpace(*p.Name))
	}
	if p.TagID != nil {
		newTag := strings.TrimSpace(*p.TagID)
		if newTag != "" {
			if !tagID.MatchString(newTag) {
				return Object{}, BadRequest{"标签格式应为 T 加 5 位数字"}
			}
			var used int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE tag_id = ? AND id <> ?`, newTag, id).Scan(&used); err != nil {
				return Object{}, err
			}
			if used > 0 {
				return Object{}, ErrTagTaken
			}
		}
		sets = append(sets, "tag_id = NULLIF(?, '')")
		args = append(args, newTag)
	}
	if p.Closed != nil {
		sets = append(sets, "closed = ?")
		args = append(args, boolInt(*p.Closed))
	}
	if len(sets) > 0 || p.KV != nil {
		sets = append(sets, "updated_by = ?", "updated_at = ?")
		args = append(args, userID, nowMS(), id)
		if _, err := tx.ExecContext(ctx, `UPDATE objects SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
			if isUniqueTagError(err) {
				return Object{}, ErrTagTaken
			}
			return Object{}, err
		}
	}
	if p.KV != nil {
		kv, err := normalizeKV(*p.KV)
		if err != nil {
			return Object{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM object_kv WHERE object_id = ?`, id); err != nil {
			return Object{}, err
		}
		if err := insertObjectKV(ctx, tx, id, kv); err != nil {
			return Object{}, err
		}
	}
	if p.Category != nil {
		if err := touchCategory(ctx, tx, strings.TrimSpace(*p.Category)); err != nil {
			return Object{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Object{}, err
	}
	return s.GetObject(ctx, id)
}

const objectColumns = `id, kind, category, name, coalesce(tag_id, ''), closed, created_by, created_at, updated_by, updated_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanObject(sc scanner) (Object, error) {
	var o Object
	err := sc.Scan(&o.ID, &o.Kind, &o.Category, &o.Name, &o.TagID, &o.Closed,
		&o.CreatedBy, &o.CreatedAt, &o.UpdatedBy, &o.UpdatedAt)
	return o, err
}

func normalizeKV(in []KV) ([]KV, error) {
	out := make([]KV, 0, len(in))
	for _, row := range in {
		row.Key = strings.TrimSpace(row.Key)
		if strings.TrimSpace(row.Value) == "" {
			continue
		}
		if row.Color != "" && !hexColor.MatchString(row.Color) {
			return nil, BadRequest{"颜色格式应为 #RRGGBB"}
		}
		out = append(out, row)
	}
	return out, nil
}

func insertObjectKV(ctx context.Context, tx *sql.Tx, objectID string, kv []KV) error {
	for i, row := range kv {
		if _, err := tx.ExecContext(ctx, `INSERT INTO object_kv (object_id, pos, k, v, color) VALUES (?, ?, ?, ?, NULLIF(?, ''))`,
			objectID, i, row.Key, row.Value, row.Color); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) loadObjectKV(ctx context.Context, objectID string) ([]KV, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT k, v, coalesce(color, '') FROM object_kv WHERE object_id = ? ORDER BY pos`, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var kv []KV
	for rows.Next() {
		var row KV
		if err := rows.Scan(&row.Key, &row.Value, &row.Color); err != nil {
			return nil, err
		}
		kv = append(kv, row)
	}
	return kv, rows.Err()
}

func nextObjectID(ctx context.Context, tx *sql.Tx, kind string) (string, error) {
	prefix := "O"
	switch kind {
	case "item":
		prefix = "I"
	case "case":
		prefix = "C"
	}
	last, err := takeCounter(ctx, tx, "object:"+prefix, 1, 1)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%05d", prefix, last), nil
}

func checkKind(kind string) error {
	switch kind {
	case "item", "case", "unknown":
		return nil
	default:
		return BadRequest{"类型只能是 item、case 或 unknown"}
	}
}

func isUniqueTagError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: objects.tag_id")
}
