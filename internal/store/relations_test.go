package store

import (
	"context"
	"testing"
)

func TestRecordRelatesItsObjects(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	caseObj, err := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "华兴科技", UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := s.CreateRecord(ctx, RecordInput{
		ObjectIDs:  []string{caseObj.ID},
		NewObjects: []ObjectInput{{Kind: "item", Name: "设备", TagID: "T00820"}},
		UserID:     u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	itemID := rec.ObjectIDs[1]
	item, err := s.GetObject(ctx, itemID)
	if err != nil {
		t.Fatal(err)
	}
	if len(item.Related) != 1 || item.Related[0].ID != caseObj.ID {
		t.Fatalf("item related = %+v", item.Related)
	}
	back, err := s.GetObject(ctx, caseObj.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Related) != 1 || back.Related[0].ID != itemID {
		t.Fatalf("case related = %+v", back.Related)
	}
}

func TestRelateAndUnrelate(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	a, _ := s.CreateObject(ctx, ObjectInput{Kind: "item", Name: "A", UserID: u.ID})
	b, _ := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "B", UserID: u.ID})
	if err := s.RelateObjects(ctx, a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RelateObjects(ctx, b.ID, a.ID); err != nil {
		t.Fatalf("duplicate relation: %v", err)
	}
	refs, err := s.relatedObjects(ctx, a.ID)
	if err != nil || len(refs) != 1 {
		t.Fatalf("related = %+v %v", refs, err)
	}
	if err := s.UnrelateObjects(ctx, a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	refs, err = s.relatedObjects(ctx, a.ID)
	if err != nil || len(refs) != 0 {
		t.Fatalf("after unrelate = %+v %v", refs, err)
	}
}

func TestPinsReplace(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	o, _ := s.CreateObject(ctx, ObjectInput{Kind: "item", Name: "设备", UserID: u.ID})
	if err := s.ReplacePins(ctx, o.ID, u.ID, []Pin{{Key: "SN", Value: "LC001"}}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetObject(ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pins) != 1 || got.Pins[0].Value != "LC001" {
		t.Fatalf("pins = %+v", got.Pins)
	}
	if err := s.ReplacePins(ctx, o.ID, u.ID, []Pin{{Key: "IMEI", Value: "8600"}}); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetObject(ctx, o.ID)
	if len(got.Pins) != 1 || got.Pins[0].Key != "IMEI" {
		t.Fatalf("pins after replace = %+v", got.Pins)
	}
}

func TestPhotoRegionsAreSearchable(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	rec, err := s.CreateRecord(ctx, RecordInput{
		NewObjects: []ObjectInput{{Kind: "case", Name: "调试"}},
		Photos:     []PhotoMeta{{ID: "P0123456789abcdef", Mime: "image/png", Size: 1, SHA256: "x"}},
		UserID:     u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	photoID := rec.Photos[0].ID
	added, err := s.AddPhotoRegions(ctx, photoID, u.ID, []Region{{
		Source: "barcode", X: 0.1, Y: 0.1, W: 0.2, H: 0.1, CodeType: "qr", Value: "SF9876543210",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0].ID == "" {
		t.Fatalf("added = %+v", added)
	}
	regions, err := s.PhotoRegions(ctx, photoID)
	if err != nil || len(regions) != 1 || regions[0].Value != "SF9876543210" {
		t.Fatalf("regions = %+v %v", regions, err)
	}
	results, err := s.SearchObjects(ctx, "9876")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].ID != rec.ObjectIDs[0] {
		t.Fatalf("search = %+v", results)
	}
	if len(results[0].Matched) == 0 || results[0].Matched[0] != "识别：SF9876543210" {
		t.Fatalf("matched = %+v", results[0].Matched)
	}
	if err := s.DeletePhotoRegion(ctx, added[0].ID, u.ID); err != nil {
		t.Fatal(err)
	}
}

func TestRegionBoundsRejected(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	rec, _ := s.CreateRecord(ctx, RecordInput{
		NewObjects: []ObjectInput{{Kind: "item", Name: "设备"}},
		Photos:     []PhotoMeta{{ID: "P0123456789abcdef", Mime: "image/png", Size: 1, SHA256: "x"}},
		UserID:     u.ID,
	})
	_, err := s.AddPhotoRegions(ctx, rec.Photos[0].ID, u.ID, []Region{{Source: "manual", X: 0.9, Y: 0.1, W: 0.2, H: 0.1, Value: "x"}})
	if err == nil {
		t.Fatal("out of bounds region accepted")
	}
}
