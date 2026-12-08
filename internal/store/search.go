package store

import (
	"context"
	"sort"
	"strings"
)

// SearchObjects finds objects by id, name, tag and KV values in the object or
// its records. Every whitespace separated word must match; exact identifiers
// rank first.
func (s *Store) SearchObjects(ctx context.Context, q string) ([]Object, error) {
	words := strings.Fields(q)
	if len(words) == 0 {
		return s.ListObjects(ctx, "", "")
	}
	where, args := searchWhere(words)
	rows, err := s.db.QueryContext(ctx, `SELECT `+objectColumns+` FROM objects o WHERE `+where+` ORDER BY o.updated_at DESC LIMIT 100`, args...)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range objects {
		objKV, err := s.loadObjectKV(ctx, objects[i].ID)
		if err != nil {
			return nil, err
		}
		recKV, err := s.objectRecordKV(ctx, objects[i].ID)
		if err != nil {
			return nil, err
		}
		regions, err := s.objectRegionValues(ctx, objects[i].ID)
		if err != nil {
			return nil, err
		}
		objects[i].KV = objKV
		objects[i].Matched = matchedTerms(objects[i], recKV, regions, words)
	}
	lowerQ := strings.ToLower(strings.TrimSpace(q))
	sort.SliceStable(objects, func(i, j int) bool {
		ei, ej := exactMatch(objects[i], lowerQ), exactMatch(objects[j], lowerQ)
		if ei != ej {
			return ei
		}
		return objects[i].UpdatedAt > objects[j].UpdatedAt
	})
	return objects, nil
}

func searchWhere(words []string) (string, []any) {
	clauses := make([]string, 0, len(words))
	args := make([]any, 0, len(words)*7)
	for _, word := range words {
		w := strings.ToLower(word)
		clauses = append(clauses, `(instr(lower(o.id), ?) > 0
			OR instr(lower(o.name), ?) > 0
			OR instr(lower(coalesce(o.tag_id, '')), ?) > 0
			OR EXISTS (SELECT 1 FROM object_kv kv WHERE kv.object_id = o.id
				AND (instr(lower(kv.k), ?) > 0 OR instr(lower(kv.v), ?) > 0))
			OR EXISTS (SELECT 1 FROM record_objects ro JOIN record_kv rk ON rk.record_id = ro.record_id
				WHERE ro.object_id = o.id AND (instr(lower(rk.k), ?) > 0 OR instr(lower(rk.v), ?) > 0))
			OR EXISTS (SELECT 1 FROM record_objects ro JOIN photos p ON p.record_id = ro.record_id
				JOIN photo_regions pr ON pr.photo_id = p.id
				WHERE ro.object_id = o.id AND instr(lower(pr.value), ?) > 0))`)
		args = append(args, w, w, w, w, w, w, w, w)
	}
	return strings.Join(clauses, " AND "), args
}

func matchedTerms(o Object, recordKV []KV, regionValues []string, words []string) []string {
	var matched []string
	seen := map[string]bool{}
	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			matched = append(matched, s)
		}
	}
	addKV := func(row KV, word string) bool {
		if !strings.Contains(strings.ToLower(row.Key), word) && !strings.Contains(strings.ToLower(row.Value), word) {
			return false
		}
		if row.Key != "" {
			add(row.Key + "：" + row.Value)
		} else {
			add(row.Value)
		}
		return true
	}
	for _, word := range words {
		w := strings.ToLower(word)
		switch {
		case strings.Contains(strings.ToLower(o.Name), w):
			add("名称：" + o.Name)
		case strings.Contains(strings.ToLower(o.TagID), w):
			add("标签：" + o.TagID)
		case strings.Contains(strings.ToLower(o.ID), w):
			add("ID：" + o.ID)
		default:
			found := false
			for _, row := range o.KV {
				if addKV(row, w) {
					found = true
					break
				}
			}
			if !found {
				for _, row := range recordKV {
					if addKV(row, w) {
						found = true
						break
					}
				}
			}
			if !found {
				for _, value := range regionValues {
					if strings.Contains(strings.ToLower(value), w) {
						add("识别：" + value)
						break
					}
				}
			}
		}
	}
	if len(matched) > 3 {
		matched = matched[:3]
	}
	return matched
}

func exactMatch(o Object, lowerQ string) bool {
	if lowerQ == "" {
		return false
	}
	if strings.ToLower(o.ID) == lowerQ || strings.ToLower(o.TagID) == lowerQ || strings.ToLower(o.Name) == lowerQ {
		return true
	}
	for _, row := range o.KV {
		if strings.ToLower(strings.TrimSpace(row.Value)) == lowerQ {
			return true
		}
	}
	return false
}

func (s *Store) objectRegionValues(ctx context.Context, objectID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT pr.value FROM photo_regions pr
		JOIN photos p ON p.id = pr.photo_id
		JOIN record_objects ro ON ro.record_id = p.record_id
		WHERE ro.object_id = ? AND pr.value <> '' ORDER BY pr.created_at DESC`, objectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var values []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, rows.Err()
}

func (s *Store) objectRecordKV(ctx context.Context, objectID string) ([]KV, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT rk.k, rk.v, coalesce(rk.color, '')
		FROM record_kv rk JOIN record_objects ro ON ro.record_id = rk.record_id
		WHERE ro.object_id = ? ORDER BY rk.record_id DESC, rk.pos`, objectID)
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
