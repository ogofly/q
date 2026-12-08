package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"q/internal/auth"
	"q/internal/store"
)

func testHandler(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	hash, err := auth.HashPassword("q-demo-2026")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateUser(context.Background(), "liumin", "刘敏", "销售", hash); err != nil {
		t.Fatal(err)
	}
	return New(st, false), st
}

func doLogin(t *testing.T, h http.Handler, username, password string) (*httptest.ResponseRecorder, *http.Cookie) {
	t.Helper()
	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookie {
			return w, c
		}
	}
	return w, nil
}

func withCookie(req *http.Request, c *http.Cookie) *http.Request {
	req.AddCookie(c)
	return req
}

func TestLoginThenMe(t *testing.T) {
	h, _ := testHandler(t)
	w, cookie := doLogin(t, h, "liumin", "q-demo-2026")
	if w.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", w.Code, w.Body.String())
	}
	if cookie == nil || !cookie.HttpOnly {
		t.Fatalf("session cookie = %+v", cookie)
	}
	req := withCookie(httptest.NewRequest(http.MethodGet, "/api/me", nil), cookie)
	me := httptest.NewRecorder()
	h.ServeHTTP(me, req)
	if me.Code != http.StatusOK {
		t.Fatalf("me status = %d", me.Code)
	}
	var u store.User
	if err := json.Unmarshal(me.Body.Bytes(), &u); err != nil || u.Username != "liumin" {
		t.Fatalf("me body = %s (%v)", me.Body.String(), err)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	h, _ := testHandler(t)
	w, cookie := doLogin(t, h, "liumin", "wrong")
	if w.Code != http.StatusUnauthorized || cookie != nil {
		t.Fatalf("status = %d cookie = %+v", w.Code, cookie)
	}
}

func TestDisabledUserCannotLogin(t *testing.T) {
	h, st := testHandler(t)
	if err := st.SetUserDisabled(context.Background(), "liumin", true); err != nil {
		t.Fatal(err)
	}
	w, _ := doLogin(t, h, "liumin", "q-demo-2026")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestMeRequiresLogin(t *testing.T) {
	h, _ := testHandler(t)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestCrossOriginWriteRejected(t *testing.T) {
	h, _ := testHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	req.Header.Set("Origin", "http://evil.example")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestLogoutInvalidatesSession(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")
	req := withCookie(httptest.NewRequest(http.MethodPost, "/api/logout", nil), cookie)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d", w.Code)
	}
	me := httptest.NewRecorder()
	h.ServeHTTP(me, withCookie(httptest.NewRequest(http.MethodGet, "/api/me", nil), cookie))
	if me.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout = %d", me.Code)
	}
}
