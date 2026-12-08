package store

import (
	"context"
	"errors"
	"testing"
)

func TestCreateRecordWithNewObjectsAndPhotos(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	existing, err := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "华兴科技 · 设备调试", UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := s.CreateRecord(ctx, RecordInput{
		Title:     "收货",
		ObjectIDs: []string{existing.ID, existing.ID},
		KV:        []KV{{Key: "外观", Value: "正常"}, {Key: "", Value: "附电源适配器"}},
		NewObjects: []ObjectInput{{
			Kind: "item", Name: "路灯控制器", TagID: "T00820",
			KV: []KV{{Key: "SN", Value: "LC001"}},
		}},
		Photos: []PhotoMeta{{ID: "P0123456789abcdef", Mime: "image/png", Size: 3, SHA256: "abc"}},
		UserID: u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.ObjectIDs) != 2 {
		t.Fatalf("objectIds = %v", rec.ObjectIDs)
	}
	if len(rec.KV) != 2 || rec.KV[0].Key != "外观" {
		t.Fatalf("kv = %+v", rec.KV)
	}
	if len(rec.Photos) != 1 || rec.Photos[0].SHA256 != "abc" {
		t.Fatalf("photos = %+v", rec.Photos)
	}
	item, err := s.GetObject(ctx, "I00001")
	if err != nil {
		t.Fatal(err)
	}
	if item.TagID != "T00820" || item.KV[0].Value != "LC001" {
		t.Fatalf("new object = %+v", item)
	}

	records, err := s.ListObjectRecords(ctx, existing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].ID != rec.ID {
		t.Fatalf("records = %+v", records)
	}
}

func TestEmptyRecordRejected(t *testing.T) {
	s := mustOpen(t)
	u := testUser(t, s)
	_, err := s.CreateRecord(context.Background(), RecordInput{UserID: u.ID})
	var bad BadRequest
	if !errors.As(err, &bad) {
		t.Fatalf("err = %v, want BadRequest", err)
	}
}

func TestRecordIdempotency(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	in := RecordInput{
		Title: "打包", IdempotencyKey: "key-1", UserID: u.ID,
		NewObjects: []ObjectInput{{Kind: "item", Name: "包裹"}},
		KV:         []KV{{Key: "配件", Value: "电源"}},
	}
	first, err := s.CreateRecord(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateRecord(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("retry created a new record: %s vs %s", first.ID, second.ID)
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("records = %d, want 1", count)
	}
	byKey, ok, err := s.RecordByKey(ctx, "key-1")
	if err != nil || !ok || byKey.ID != first.ID {
		t.Fatalf("RecordByKey = %+v %v %v", byKey, ok, err)
	}
}

func TestUpdateRecordKV(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	rec, err := s.CreateRecord(ctx, RecordInput{
		Title: "收货", KV: []KV{{Key: "外观", Value: "划痕"}}, UserID: u.ID,
		NewObjects: []ObjectInput{{Kind: "item", Name: "设备"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	title := "收货（更正）"
	kv := []KV{{Key: "外观", Value: "正常"}}
	updated, err := s.UpdateRecord(ctx, rec.ID, u.ID, RecordPatch{Title: &title, KV: &kv})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != title || updated.KV[0].Value != "正常" {
		t.Fatalf("updated = %+v", updated)
	}
}

func TestSearchFindsRecordKV(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	obj, err := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "华兴科技", UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, RecordInput{
		ObjectIDs: []string{obj.ID},
		KV:        []KV{{Key: "调试需求", Value: "排查无法联网"}},
		UserID:    u.ID,
	}); err != nil {
		t.Fatal(err)
	}
	results, err := s.SearchObjects(ctx, "联网")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].ID != obj.ID {
		t.Fatalf("results = %+v", results)
	}
	if len(results[0].Matched) == 0 || results[0].Matched[0] != "调试需求：排查无法联网" {
		t.Fatalf("matched = %+v", results[0].Matched)
	}
}
