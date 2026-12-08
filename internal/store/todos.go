package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var ErrTodoNotFound = errors.New("待办不存在")

type Todo struct {
	ID             string      `json:"id"`
	Text           string      `json:"text"`
	To             string      `json:"to"`
	CreatedBy      string      `json:"createdBy"`
	CreatedAt      int64       `json:"createdAt"`
	Due            string      `json:"due,omitempty"`
	Action         string      `json:"action,omitempty"`
	TargetObjectID string      `json:"targetObjectId,omitempty"`
	Objects        []ObjectRef `json:"objects,omitempty"`
	Done           bool        `json:"done"`
	DoneBy         string      `json:"doneBy,omitempty"`
	DoneAt         int64       `json:"doneAt,omitempty"`
}

type TodoInput struct {
	Text           string
	To             string
	Due            string
	Action         string
	TargetObjectID string
	ObjectIDs      []string
}

func (s *Store) CreateTodo(ctx context.Context, userID string, in TodoInput) (Todo, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Todo{}, err
	}
	defer tx.Rollback()
	id, err := createTodoTx(ctx, tx, userID, in)
	if err != nil {
		return Todo{}, err
	}
	if err := tx.Commit(); err != nil {
		return Todo{}, err
	}
	return s.GetTodo(ctx, id)
}

func createTodoTx(ctx context.Context, tx *sql.Tx, userID string, in TodoInput) (string, error) {
	in.Text = strings.TrimSpace(in.Text)
	if in.Text == "" {
		return "", BadRequest{"请填写需要处理的事情"}
	}
	if in.To == "" {
		return "", BadRequest{"请选择负责人"}
	}
	var active int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ? AND disabled = 0`, in.To).Scan(&active); err != nil {
		return "", err
	}
	if active == 0 {
		return "", BadRequest{"负责人不存在或已停用"}
	}
	objectIDs := uniqueStrings(in.ObjectIDs)
	if len(objectIDs) == 0 {
		return "", BadRequest{"待办需要关联对象"}
	}
	for _, objectID := range objectIDs {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM objects WHERE id = ?`, objectID).Scan(&n); err != nil {
			return "", err
		}
		if n == 0 {
			return "", ErrObjectNotFound
		}
	}
	id := newID("D")
	now := nowMS()
	if _, err := tx.ExecContext(ctx, `INSERT INTO todos
		(id, text, to_user, created_by, created_at, due, action, target_object_id, done)
		VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), 0)`,
		id, in.Text, in.To, userID, now, in.Due, in.Action, in.TargetObjectID); err != nil {
		return "", err
	}
	for _, objectID := range objectIDs {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO todo_objects (todo_id, object_id) VALUES (?, ?)`, id, objectID); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (s *Store) GetTodo(ctx context.Context, id string) (Todo, error) {
	t, err := scanTodo(s.db.QueryRowContext(ctx, `SELECT `+todoColumns+` FROM todos t WHERE t.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrTodoNotFound
	}
	if err != nil {
		return Todo{}, err
	}
	t.Objects, err = s.todoObjects(ctx, id)
	return t, err
}

func (s *Store) ListTodos(ctx context.Context, filter, userID, objectID string) ([]Todo, error) {
	query := `SELECT ` + todoColumns + ` FROM todos t`
	args := []any{}
	switch filter {
	case "mine":
		query += ` WHERE t.to_user = ?`
		args = append(args, userID)
	case "sent":
		query += ` WHERE t.created_by = ?`
		args = append(args, userID)
	case "object":
		query += ` JOIN todo_objects o ON o.todo_id = t.id WHERE o.object_id = ?`
		args = append(args, objectID)
	}
	query += ` ORDER BY t.done ASC, t.created_at DESC LIMIT 200`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var todos []Todo
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range todos {
		if todos[i].Objects, err = s.todoObjects(ctx, todos[i].ID); err != nil {
			return nil, err
		}
	}
	return todos, nil
}

func (s *Store) SetTodoDone(ctx context.Context, id, userID string, done bool) (Todo, error) {
	var doneBy any
	var doneAt any
	if done {
		doneBy = userID
		doneAt = nowMS()
	}
	res, err := s.db.ExecContext(ctx, `UPDATE todos SET done = ?, done_by = ?, done_at = ? WHERE id = ?`,
		boolInt(done), doneBy, doneAt, id)
	if err != nil {
		return Todo{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Todo{}, err
	}
	if n == 0 {
		return Todo{}, ErrTodoNotFound
	}
	return s.GetTodo(ctx, id)
}

func (s *Store) SetWatch(ctx context.Context, objectID, userID string, on bool) error {
	if on {
		_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO watches (object_id, user_id, created_at) VALUES (?, ?, ?)`,
			objectID, userID, nowMS())
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM watches WHERE object_id = ? AND user_id = ?`, objectID, userID)
	return err
}

func (s *Store) ListWatchedObjects(ctx context.Context, userID string) ([]Object, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+objectColumns+` FROM objects
		WHERE id IN (SELECT object_id FROM watches WHERE user_id = ?)
		ORDER BY updated_at DESC LIMIT 200`, userID)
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

const todoColumns = `t.id, t.text, t.to_user, t.created_by, t.created_at, t.due, t.action,
	coalesce(t.target_object_id, ''), t.done, coalesce(t.done_by, ''), coalesce(t.done_at, 0)`

func scanTodo(sc scanner) (Todo, error) {
	var t Todo
	err := sc.Scan(&t.ID, &t.Text, &t.To, &t.CreatedBy, &t.CreatedAt, &t.Due, &t.Action,
		&t.TargetObjectID, &t.Done, &t.DoneBy, &t.DoneAt)
	return t, err
}

func (s *Store) todoObjects(ctx context.Context, id string) ([]ObjectRef, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT o.id, o.kind, o.category, o.name, coalesce(o.tag_id, ''), o.closed
		FROM todo_objects to2 JOIN objects o ON o.id = to2.object_id
		WHERE to2.todo_id = ? ORDER BY o.name`, id)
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

func (s *Store) watchers(ctx context.Context, objectID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT user_id FROM watches WHERE object_id = ? ORDER BY created_at`, objectID)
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
