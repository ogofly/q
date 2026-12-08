package store

import (
	"context"
	"database/sql"
	"errors"
	"math"
)

var ErrRegionNotFound = errors.New("标注不存在")

type Region struct {
	ID         string   `json:"id"`
	PhotoID    string   `json:"photoId"`
	Source     string   `json:"source"`
	X          float64  `json:"x"`
	Y          float64  `json:"y"`
	W          float64  `json:"w"`
	H          float64  `json:"h"`
	CodeType   string   `json:"codeType,omitempty"`
	Value      string   `json:"value"`
	Confidence *float64 `json:"confidence,omitempty"`
	CreatedBy  string   `json:"createdBy"`
	CreatedAt  int64    `json:"createdAt"`
}

func (s *Store) PhotoRegions(ctx context.Context, photoID string) ([]Region, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM photos WHERE id = ?`, photoID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrPhotoNotFound
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, photo_id, source, x, y, w, h, code_type, value, confidence, created_by, created_at
		FROM photo_regions WHERE photo_id = ? ORDER BY created_at, id`, photoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var regions []Region
	for rows.Next() {
		var r Region
		var confidence sql.NullFloat64
		if err := rows.Scan(&r.ID, &r.PhotoID, &r.Source, &r.X, &r.Y, &r.W, &r.H,
			&r.CodeType, &r.Value, &confidence, &r.CreatedBy, &r.CreatedAt); err != nil {
			return nil, err
		}
		if confidence.Valid {
			r.Confidence = &confidence.Float64
		}
		regions = append(regions, r)
	}
	return regions, rows.Err()
}

func (s *Store) AddPhotoRegions(ctx context.Context, photoID, userID string, in []Region) ([]Region, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM photos WHERE id = ?`, photoID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrPhotoNotFound
	}
	now := nowMS()
	var added []Region
	for _, r := range in {
		if err := checkRegion(r); err != nil {
			return nil, err
		}
		r.ID = newID("A")
		r.PhotoID = photoID
		r.CreatedBy = userID
		r.CreatedAt = now
		if _, err := tx.ExecContext(ctx, `INSERT INTO photo_regions
			(id, photo_id, source, x, y, w, h, code_type, value, confidence, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			r.ID, r.PhotoID, r.Source, r.X, r.Y, r.W, r.H, r.CodeType, r.Value, r.Confidence, r.CreatedBy, r.CreatedAt); err != nil {
			return nil, err
		}
		added = append(added, r)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return added, nil
}

func (s *Store) DeletePhotoRegion(ctx context.Context, regionID, userID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM photo_regions WHERE id = ?`, regionID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRegionNotFound
	}
	return nil
}

func checkRegion(r Region) error {
	switch r.Source {
	case "barcode", "ocr", "manual":
	default:
		return BadRequest{"标注来源只能是 barcode、ocr 或 manual"}
	}
	if r.X < 0 || r.Y < 0 || r.W <= 0 || r.H <= 0 || r.X+r.W > 1.0001 || r.Y+r.H > 1.0001 {
		return BadRequest{"标注坐标必须在原图范围内"}
	}
	if r.Confidence != nil && (math.IsNaN(*r.Confidence) || *r.Confidence < 0 || *r.Confidence > 1) {
		return BadRequest{"置信度必须在 0 到 1 之间"}
	}
	if r.Value == "" && r.CodeType == "" {
		return BadRequest{"标注需要内容"}
	}
	return nil
}
