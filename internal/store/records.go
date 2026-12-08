package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var (
	ErrRecordNotFound = errors.New("记录不存在")
	ErrPhotoNotFound  = errors.New("图片不存在")
)

type Photo struct {
	ID        string `json:"id"`
	Mime      string `json:"mime"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	CreatedAt int64  `json:"createdAt"`
}

type PhotoMeta struct {
	ID     string
	Mime   string
	Size   int64
	SHA256 string
}

type Record struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	ObjectIDs []string `json:"objectIds"`
	KV        []KV     `json:"kv,omitempty"`
	Photos    []Photo  `json:"photos,omitempty"`
	CreatedBy string   `json:"createdBy"`
	CreatedAt int64    `json:"createdAt"`
	UpdatedBy string   `json:"updatedBy"`
	UpdatedAt int64    `json:"updatedAt"`
}

type RecordInput struct {
	Title          string
	KV             []KV
	ObjectIDs      []string
	NewObjects     []ObjectInput
	Photos         []PhotoMeta
	IdempotencyKey string
	UserID         string
	TemplateScope  string
	FieldKeys      []Field
	CompleteTodoID string
	NextTodo       *TodoInput
}

type RecordPatch struct {
	Title *string `json:"title"`
	KV    *[]KV   `json:"kv"`
}

func (s *Store) CreateRecord(ctx context.Context, in RecordInput) (Record, error) {
	kv, err := normalizeKV(in.KV)
	if err != nil {
		return Record{}, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" && len(kv) == 0 && len(in.Photos) == 0 && len(in.NewObjects) == 0 {
		return Record{}, BadRequest{"记录不能为空"}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Record{}, err
	}
	defer tx.Rollback()

	if in.IdempotencyKey != "" {
		var existing string
		err := tx.QueryRowContext(ctx, `SELECT record_id FROM submissions WHERE idempotency_key = ?`, in.IdempotencyKey).Scan(&existing)
		if err == nil {
			tx.Rollback()
			return s.GetRecord(ctx, existing)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Record{}, err
		}
	}

	objectIDs := uniqueStrings(in.ObjectIDs)
	for _, draft := range in.NewObjects {
		draft.UserID = in.UserID
		id, err := createObjectTx(ctx, tx, draft)
		if err != nil {
			return Record{}, err
		}
		objectIDs = append(objectIDs, id)
	}
	for _, id := range objectIDs {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE id = ?`, id).Scan(&n); err != nil {
			return Record{}, err
		}
		if n == 0 {
			return Record{}, ErrObjectNotFound
		}
	}
	// Objects explicitly recorded together are related; this is what connects a
	// new item to its case without a separate step.
	for i := 0; i < len(objectIDs); i++ {
		for j := i + 1; j < len(objectIDs); j++ {
			if err := relateTx(ctx, tx, objectIDs[i], objectIDs[j]); err != nil {
				return Record{}, err
			}
		}
	}

	recordID := newID("R")
	now := nowMS()
	if _, err := tx.ExecContext(ctx, `INSERT INTO records (id, title, created_by, created_at, updated_by, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, recordID, title, in.UserID, now, in.UserID, now); err != nil {
		return Record{}, err
	}
	for _, objectID := range objectIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO record_objects (record_id, object_id) VALUES (?, ?)`, recordID, objectID); err != nil {
			return Record{}, err
		}
	}
	for i, row := range kv {
		if _, err := tx.ExecContext(ctx, `INSERT INTO record_kv (record_id, pos, k, v, color) VALUES (?, ?, ?, ?, NULLIF(?, ''))`,
			recordID, i, row.Key, row.Value, row.Color); err != nil {
			return Record{}, err
		}
	}
	for i, p := range in.Photos {
		if _, err := tx.ExecContext(ctx, `INSERT INTO photos (id, record_id, pos, filename, mime, size, sha256, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, p.ID, recordID, i, p.ID, p.Mime, p.Size, p.SHA256, now); err != nil {
			return Record{}, err
		}
	}
	if in.IdempotencyKey != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO submissions (idempotency_key, record_id, created_at) VALUES (?, ?, ?)`,
			in.IdempotencyKey, recordID, now); err != nil {
			return Record{}, err
		}
	}
	fields := in.FieldKeys
	if len(fields) == 0 {
		for _, row := range kv {
			if row.Key != "" {
				fields = append(fields, Field{Key: row.Key, Color: row.Color})
			}
		}
	}
	if err := updateRecentTemplate(ctx, tx, in.TemplateScope, fields); err != nil {
		return Record{}, err
	}
	if in.CompleteTodoID != "" {
		res, err := tx.ExecContext(ctx, `UPDATE todos SET done = 1, done_by = ?, done_at = ? WHERE id = ?`,
			in.UserID, now, in.CompleteTodoID)
		if err != nil {
			return Record{}, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return Record{}, err
		}
		if n == 0 {
			return Record{}, ErrTodoNotFound
		}
	}
	if in.NextTodo != nil {
		next := *in.NextTodo
		if len(next.ObjectIDs) == 0 {
			next.ObjectIDs = objectIDs
		}
		if next.TargetObjectID == "" && len(objectIDs) > 0 {
			next.TargetObjectID = objectIDs[0]
		}
		if _, err := createTodoTx(ctx, tx, in.UserID, next); err != nil {
			return Record{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Record{}, err
	}
	return s.GetRecord(ctx, recordID)
}

func (s *Store) GetRecord(ctx context.Context, id string) (Record, error) {
	var rec Record
	err := s.db.QueryRowContext(ctx, `SELECT id, title, created_by, created_at, updated_by, updated_at
		FROM records WHERE id = ?`, id).
		Scan(&rec.ID, &rec.Title, &rec.CreatedBy, &rec.CreatedAt, &rec.UpdatedBy, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrRecordNotFound
	}
	if err != nil {
		return Record{}, err
	}
	if rec.ObjectIDs, err = s.recordObjects(ctx, id); err != nil {
		return Record{}, err
	}
	if rec.KV, err = s.recordKV(ctx, id); err != nil {
		return Record{}, err
	}
	if rec.Photos, err = s.recordPhotos(ctx, id); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (s *Store) RecordByKey(ctx context.Context, key string) (Record, bool, error) {
	var recordID string
	err := s.db.QueryRowContext(ctx, `SELECT record_id FROM submissions WHERE idempotency_key = ?`, key).Scan(&recordID)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	rec, err := s.GetRecord(ctx, recordID)
	return rec, true, err
}

func (s *Store) ListObjectRecords(ctx context.Context, objectID string) ([]Record, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE id = ?`, objectID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrObjectNotFound
	}
	rows, err := s.db.QueryContext(ctx, `SELECT r.id FROM records r
		JOIN record_objects ro ON ro.record_id = r.id
		WHERE ro.object_id = ? ORDER BY r.created_at DESC, r.id DESC LIMIT 200`, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(ids))
	for _, id := range ids {
		rec, err := s.GetRecord(ctx, id)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, nil
}

func (s *Store) UpdateRecord(ctx context.Context, id, userID string, p RecordPatch) (Record, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Record{}, err
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM records WHERE id = ?`, id).Scan(&exists); err != nil {
		return Record{}, err
	}
	if exists == 0 {
		return Record{}, ErrRecordNotFound
	}
	sets := []string{"updated_by = ?", "updated_at = ?"}
	args := []any{userID, nowMS()}
	if p.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, strings.TrimSpace(*p.Title))
	}
	args = append(args, id)
	if _, err := tx.ExecContext(ctx, `UPDATE records SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		return Record{}, err
	}
	if p.KV != nil {
		kv, err := normalizeKV(*p.KV)
		if err != nil {
			return Record{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM record_kv WHERE record_id = ?`, id); err != nil {
			return Record{}, err
		}
		for i, row := range kv {
			if _, err := tx.ExecContext(ctx, `INSERT INTO record_kv (record_id, pos, k, v, color) VALUES (?, ?, ?, ?, NULLIF(?, ''))`,
				id, i, row.Key, row.Value, row.Color); err != nil {
				return Record{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Record{}, err
	}
	return s.GetRecord(ctx, id)
}

func (s *Store) Photo(ctx context.Context, id string) (Photo, error) {
	var p Photo
	err := s.db.QueryRowContext(ctx, `SELECT id, mime, size, sha256, created_at FROM photos WHERE id = ?`, id).
		Scan(&p.ID, &p.Mime, &p.Size, &p.SHA256, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Photo{}, ErrPhotoNotFound
	}
	return p, err
}

func (s *Store) recordObjects(ctx context.Context, recordID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT object_id FROM record_objects WHERE record_id = ? ORDER BY object_id`, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) recordKV(ctx context.Context, recordID string) ([]KV, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT k, v, coalesce(color, '') FROM record_kv WHERE record_id = ? ORDER BY pos`, recordID)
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

func (s *Store) recordPhotos(ctx context.Context, recordID string) ([]Photo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, mime, size, sha256, created_at FROM photos WHERE record_id = ? ORDER BY pos`, recordID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var photos []Photo
	for rows.Next() {
		var p Photo
		if err := rows.Scan(&p.ID, &p.Mime, &p.Size, &p.SHA256, &p.CreatedAt); err != nil {
			return nil, err
		}
		photos = append(photos, p)
	}
	return photos, rows.Err()
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
