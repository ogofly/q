package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"q/internal/store"
)

func authedRequest(t *testing.T, h http.Handler, cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestObjectLifecycleAPI(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")

	w := authedRequest(t, h, cookie, http.MethodPost, "/api/objects", `{
		"kind":"item","category":"路灯控制器","name":"路灯控制器","tagId":"T00820",
		"kv":[{"key":"SN","value":"LC001"},{"key":"","value":"备注"}]
	}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", w.Code, w.Body.String())
	}
	var o store.Object
	if err := json.Unmarshal(w.Body.Bytes(), &o); err != nil {
		t.Fatal(err)
	}
	if o.ID != "I00001" || len(o.KV) != 2 {
		t.Fatalf("object = %+v", o)
	}

	got := authedRequest(t, h, cookie, http.MethodGet, "/api/objects/"+o.ID, "")
	if got.Code != http.StatusOK {
		t.Fatalf("get = %d", got.Code)
	}

	found := authedRequest(t, h, cookie, http.MethodGet, "/api/search?q=LC001", "")
	if found.Code != http.StatusOK {
		t.Fatalf("search = %d", found.Code)
	}
	var results []store.Object
	if err := json.Unmarshal(found.Body.Bytes(), &results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].ID != o.ID {
		t.Fatalf("results = %+v", results)
	}
	if len(results[0].Matched) == 0 {
		t.Fatal("missing match reason")
	}
}

func TestTagConflictAPI(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")
	body := `{"kind":"item","tagId":"T00822"}`
	if w := authedRequest(t, h, cookie, http.MethodPost, "/api/objects", body); w.Code != http.StatusCreated {
		t.Fatalf("first create = %d", w.Code)
	}
	w := authedRequest(t, h, cookie, http.MethodPost, "/api/objects", body)
	if w.Code != http.StatusConflict {
		t.Fatalf("second create = %d %s", w.Code, w.Body.String())
	}
}

func TestObjectsRequireLogin(t *testing.T) {
	h, _ := testHandler(t)
	for _, path := range []string{"/api/objects", "/api/search?q=x", "/api/categories", "/api/users"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s = %d", path, w.Code)
		}
	}
}
