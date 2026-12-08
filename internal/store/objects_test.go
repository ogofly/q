package store

import (
	"context"
	"errors"
	"testing"
)

func testUser(t *testing.T, s *Store) User {
	t.Helper()
	u, err := s.CreateUser(context.Background(), "tester", "测试员", "", "hash")
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestCreateObjectKeepsOrderAndDropsEmptyRows(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	o, err := s.CreateObject(ctx, ObjectInput{
		Kind: "item", Category: "路灯控制器", Name: "路灯控制器", TagID: "T00820",
		KV: []KV{
			{Key: "SN", Value: "LC1"},
			{Key: "SN", Value: "LC2"},
			{Key: "", Value: "自由文字"},
			{Key: "空", Value: ""},
			{Key: "测试", Value: "通过", Color: "#BBF7D0"},
		},
		UserID: u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.ID != "I00001" {
		t.Fatalf("id = %q, want I00001", o.ID)
	}
	if o.TagID != "T00820" {
		t.Fatalf("tagId = %q", o.TagID)
	}
	if len(o.KV) != 4 {
		t.Fatalf("kv = %+v, want 4 rows", o.KV)
	}
	want := []string{"SN", "SN", "", "测试"}
	for i, key := range want {
		if o.KV[i].Key != key {
			t.Fatalf("kv[%d].key = %q, want %q", i, o.KV[i].Key, key)
		}
	}
	if o.KV[3].Color != "#BBF7D0" {
		t.Fatalf("color = %q", o.KV[3].Color)
	}
	got, err := s.GetObject(ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.KV) != 4 || got.KV[2].Value != "自由文字" {
		t.Fatalf("reloaded kv = %+v", got.KV)
	}
}

func TestTagIDIsUnique(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	first, err := s.CreateObject(ctx, ObjectInput{Kind: "item", TagID: "T00821", UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateObject(ctx, ObjectInput{Kind: "item", TagID: "T00821", UserID: u.ID}); !errors.Is(err, ErrTagTaken) {
		t.Fatalf("create err = %v, want ErrTagTaken", err)
	}
	other, err := s.CreateObject(ctx, ObjectInput{Kind: "item", UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	taken := "T00821"
	if _, err := s.UpdateObject(ctx, other.ID, u.ID, ObjectPatch{TagID: &taken}); !errors.Is(err, ErrTagTaken) {
		t.Fatalf("update err = %v, want ErrTagTaken", err)
	}
	if _, err := s.UpdateObject(ctx, first.ID, u.ID, ObjectPatch{TagID: &taken}); err != nil {
		t.Fatalf("same tag on same object: %v", err)
	}
}

func TestObjectIDsUseKindPrefix(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	for _, tc := range []struct{ kind, want string }{
		{"case", "C00001"},
		{"item", "I00001"},
		{"unknown", "O00001"},
	} {
		o, err := s.CreateObject(ctx, ObjectInput{Kind: tc.kind, UserID: u.ID})
		if err != nil {
			t.Fatal(err)
		}
		if o.ID != tc.want {
			t.Fatalf("kind %s id = %q, want %q", tc.kind, o.ID, tc.want)
		}
	}
}

func TestSearchFindsChineseAndRanksExactKV(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	exact, err := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "华兴科技 · 设备调试", UserID: u.ID,
		KV: []KV{{Key: "SN", Value: "SF123"}}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "远山科技 · 样品调试", UserID: u.ID,
		KV: []KV{{Key: "寄入单号", Value: "SF1234567890"}}})
	if err != nil {
		t.Fatal(err)
	}

	results, err := s.SearchObjects(ctx, "SF123")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %d, want 2", len(results))
	}
	if results[0].ID != exact.ID {
		t.Fatalf("first result = %s, want exact %s", results[0].ID, exact.ID)
	}
	if len(results[0].Matched) == 0 {
		t.Fatal("no match reason")
	}

	chinese, err := s.SearchObjects(ctx, "科技")
	if err != nil {
		t.Fatal(err)
	}
	if len(chinese) != 2 {
		t.Fatalf("chinese results = %d, want 2", len(chinese))
	}
	found := false
	for _, o := range chinese {
		if o.ID == other.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("other object missing from chinese search")
	}
}

func TestCategoriesKeepDefaultsAndOrderCommonFirst(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	if _, err := s.SaveCategory(ctx, Category{
		Name: "设备调试", Kind: "case", Common: false,
		DefaultFields: []Field{{Key: "客户"}, {Key: "调试需求", Color: "#BBF7D0"}},
		RecordTypes:   []string{"调试", "客户反馈"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateObject(ctx, ObjectInput{Kind: "item", Category: "包裹", UserID: u.ID}); err != nil {
		t.Fatal(err)
	}
	cats, err := s.ListCategories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 {
		t.Fatalf("categories = %+v", cats)
	}
	var debug Category
	for _, c := range cats {
		if c.Name == "设备调试" {
			debug = c
		}
	}
	if len(debug.DefaultFields) != 2 || debug.DefaultFields[1].Color != "#BBF7D0" {
		t.Fatalf("default fields = %+v", debug.DefaultFields)
	}
	if len(debug.RecordTypes) != 2 {
		t.Fatalf("record types = %+v", debug.RecordTypes)
	}
	if err := s.SetCategoryCommon(ctx, "包裹", true); err != nil {
		t.Fatal(err)
	}
	cats, err = s.ListCategories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cats[0].Name != "包裹" {
		t.Fatalf("first category = %q, want 包裹", cats[0].Name)
	}
}
