package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"q/internal/store"
)

func TestRelationsPinsAndRegionsAPI(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")

	payload := `{"title":"收货","newObjects":[{"kind":"item","name":"设备","tagId":"T00820"}],"kv":[{"key":"外观","value":"正常"}]}`
	w := submitRecord(t, h, cookie, payload, onePixelPNG)
	if w.Code != http.StatusCreated {
		t.Fatalf("record = %d %s", w.Code, w.Body.String())
	}
	var rec store.Record
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	objID := rec.ObjectIDs[0]

	pins := authedRequest(t, h, cookie, http.MethodPut, "/api/objects/"+objID+"/pins", `{"pins":[{"key":"SN","value":"LC001"}]}`)
	if pins.Code != http.StatusOK {
		t.Fatalf("pins = %d %s", pins.Code, pins.Body.String())
	}

	regionBody := `{"regions":[{"source":"barcode","x":0.1,"y":0.1,"w":0.2,"h":0.1,"codeType":"qr","value":"SF123"}]}`
	added := authedRequest(t, h, cookie, http.MethodPost, "/api/photos/"+rec.Photos[0].ID+"/regions", regionBody)
	if added.Code != http.StatusCreated {
		t.Fatalf("regions = %d %s", added.Code, added.Body.String())
	}
	var regions []store.Region
	if err := json.Unmarshal(added.Body.Bytes(), &regions); err != nil || len(regions) != 1 {
		t.Fatalf("regions = %v (%v)", regions, err)
	}
	list := authedRequest(t, h, cookie, http.MethodGet, "/api/photos/"+rec.Photos[0].ID+"/regions", "")
	if list.Code != http.StatusOK {
		t.Fatalf("list regions = %d", list.Code)
	}
	if got := authedRequest(t, h, cookie, http.MethodDelete, "/api/regions/"+regions[0].ID, ""); got.Code != http.StatusNoContent {
		t.Fatalf("delete region = %d", got.Code)
	}

	other := authedRequest(t, h, cookie, http.MethodPost, "/api/objects", `{"kind":"case","name":"事项"}`)
	if other.Code != http.StatusCreated {
		t.Fatalf("second object = %d", other.Code)
	}
	var caseObj store.Object
	if err := json.Unmarshal(other.Body.Bytes(), &caseObj); err != nil {
		t.Fatal(err)
	}
	if rel := authedRequest(t, h, cookie, http.MethodPost, "/api/objects/"+objID+"/relations", `{"otherId":"`+caseObj.ID+`"}`); rel.Code != http.StatusNoContent {
		t.Fatalf("relate = %d %s", rel.Code, rel.Body.String())
	}
	detail := authedRequest(t, h, cookie, http.MethodGet, "/api/objects/"+objID, "")
	if detail.Code != http.StatusOK {
		t.Fatalf("detail = %d", detail.Code)
	}
	var got store.Object
	if err := json.Unmarshal(detail.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Related) != 1 || got.Related[0].ID != caseObj.ID || len(got.Pins) != 1 {
		t.Fatalf("detail = %+v", got)
	}
	del := authedRequest(t, h, cookie, http.MethodDelete, "/api/objects/"+objID+"/relations/"+caseObj.ID, "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("unrelate = %d", del.Code)
	}
}
