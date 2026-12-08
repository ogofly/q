package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"q/internal/store"
)

var onePixelPNG, _ = base64.StdEncoding.DecodeString(
	"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")

func submitRecord(t *testing.T, h http.Handler, cookie *http.Cookie, payload string, photo []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("payload", payload); err != nil {
		t.Fatal(err)
	}
	if photo != nil {
		fw, err := mw.CreateFormFile("photos", "photo.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(photo); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/records", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestRecordWithPhotoAndNewObject(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")
	payload := `{
		"idempotencyKey":"submit-1",
		"title":"收货",
		"kv":[{"key":"外观","value":"正常"}],
		"newObjects":[{"kind":"item","name":"路灯控制器","tagId":"T00820","kv":[{"key":"SN","value":"LC001"}]}]
	}`
	w := submitRecord(t, h, cookie, payload, onePixelPNG)
	if w.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", w.Code, w.Body.String())
	}
	var rec store.Record
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.ObjectIDs) != 1 || len(rec.Photos) != 1 {
		t.Fatalf("record = %+v", rec)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/photos/"+rec.Photos[0].ID, nil)
	req.AddCookie(cookie)
	photo := httptest.NewRecorder()
	h.ServeHTTP(photo, req)
	if photo.Code != http.StatusOK {
		t.Fatalf("photo = %d", photo.Code)
	}
	if !bytes.Equal(photo.Body.Bytes(), onePixelPNG) {
		t.Fatalf("photo bytes changed: %d vs %d", photo.Body.Len(), len(onePixelPNG))
	}
	if photo.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("content type = %q", photo.Header().Get("Content-Type"))
	}

	retry := submitRecord(t, h, cookie, payload, onePixelPNG)
	if retry.Code != http.StatusOK {
		t.Fatalf("retry = %d %s", retry.Code, retry.Body.String())
	}
	var again store.Record
	if err := json.Unmarshal(retry.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if again.ID != rec.ID {
		t.Fatalf("retry record = %s, want %s", again.ID, rec.ID)
	}

	records := authedRequest(t, h, cookie, http.MethodGet, "/api/objects/"+rec.ObjectIDs[0]+"/records", "")
	if records.Code != http.StatusOK {
		t.Fatalf("list records = %d", records.Code)
	}
	var list []store.Record
	if err := json.Unmarshal(records.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("records = %v (%v)", list, err)
	}
}

func TestFailedRecordRemovesUploadedFile(t *testing.T) {
	h, st := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")
	w := submitRecord(t, h, cookie, `{"objectIds":["C99999"]}`, onePixelPNG)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d %s", w.Code, w.Body.String())
	}
	entries, err := os.ReadDir(st.FilesDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("files left behind: %v", entries)
	}
}

func TestPhotoRequiresLogin(t *testing.T) {
	h, _ := testHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/photos/P0123456789abcdef", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestPhotoRejectsBadID(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")
	req := httptest.NewRequest(http.MethodGet, "/api/photos/..%2F..%2Fq.db", nil)
	req.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}
