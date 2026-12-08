package store

import (
	"context"
	"errors"
	"testing"
)

func mustOpen(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestPragmas(t *testing.T) {
	s := mustOpen(t)
	var journal string
	if err := s.db.QueryRow(`PRAGMA journal_mode`).Scan(&journal); err != nil {
		t.Fatal(err)
	}
	if journal != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journal)
	}
	var foreignKeys int
	if err := s.db.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}
	var synchronous int
	if err := s.db.QueryRow(`PRAGMA synchronous`).Scan(&synchronous); err != nil {
		t.Fatal(err)
	}
	if synchronous != 2 {
		t.Fatalf("synchronous = %d, want 2 (FULL)", synchronous)
	}
}

func TestMigrationIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.CreateUser(context.Background(), "liumin", "刘敏", "销售", "hash")
	if err != nil {
		t.Fatal(err)
	}
	s.Close()

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	got, err := s2.UserByID(context.Background(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Username != "liumin" {
		t.Fatalf("username = %q", got.Username)
	}
}

func TestCreateUserRejectsDuplicateCaseInsensitive(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	if _, err := s.CreateUser(ctx, "zhanggong", "张工", "技术", "hash"); err != nil {
		t.Fatal(err)
	}
	_, err := s.CreateUser(ctx, "ZhangGong", "另一个", "", "hash")
	if !errors.Is(err, ErrDuplicateUsername) {
		t.Fatalf("err = %v, want ErrDuplicateUsername", err)
	}
}

func TestPasswordResetAndDisable(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	if _, err := s.CreateUser(ctx, "wangming", "王明", "仓库", "old"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, "wangming", "new"); err != nil {
		t.Fatal(err)
	}
	_, hash, err := s.UserCredentials(ctx, "wangming")
	if err != nil {
		t.Fatal(err)
	}
	if hash != "new" {
		t.Fatalf("hash = %q", hash)
	}
	if err := s.SetUserDisabled(ctx, "wangming", true); err != nil {
		t.Fatal(err)
	}
	u, _, err := s.UserCredentials(ctx, "wangming")
	if err != nil {
		t.Fatal(err)
	}
	if !u.Disabled {
		t.Fatal("user not disabled")
	}
	if err := s.SetPassword(ctx, "missing", "x"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("err = %v, want ErrUserNotFound", err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u, err := s.CreateUser(ctx, "chenxiao", "陈晓", "发货", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateSession(ctx, u.ID, "expired", nowMS()-1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(ctx, "expired", nowMS()); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired session err = %v", err)
	}
	if err := s.CreateSession(ctx, u.ID, "live", nowMS()+60000); err != nil {
		t.Fatal(err)
	}
	got, err := s.SessionUser(ctx, "live", nowMS())
	if err != nil || got.ID != u.ID {
		t.Fatalf("live session = %+v, %v", got, err)
	}
	if err := s.DeleteSession(ctx, "live"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(ctx, "live", nowMS()); !errors.Is(err, ErrNoSession) {
		t.Fatalf("deleted session err = %v", err)
	}
}

func TestTagIDsAreSequential(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	codes, err := s.NextTagIDs(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"T00820", "T00821", "T00822"}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("codes = %v, want %v", codes, want)
		}
	}
	more, err := s.NextTagIDs(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if more[0] != "T00823" {
		t.Fatalf("next tag = %q", more[0])
	}
}
