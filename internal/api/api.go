package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"q/internal/auth"
	"q/internal/store"
)

const sessionCookie = "q_session"
const sessionTTL = 30 * 24 * time.Hour

type Server struct {
	store  *store.Store
	secure bool
}

type userKey struct{}

func New(st *store.Store, secureCookie bool) http.Handler {
	s := &Server{store: st, secure: secureCookie}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/me", s.authed(s.me))
	mux.HandleFunc("GET /api/objects", s.authed(s.listObjects))
	mux.HandleFunc("POST /api/objects", s.authed(s.createObject))
	mux.HandleFunc("GET /api/objects/{id}", s.authed(s.getObject))
	mux.HandleFunc("PATCH /api/objects/{id}", s.authed(s.updateObject))
	mux.HandleFunc("GET /api/objects/{id}/records", s.authed(s.listObjectRecords))
	mux.HandleFunc("POST /api/objects/{id}/relations", s.authed(s.addRelation))
	mux.HandleFunc("DELETE /api/objects/{id}/relations/{other}", s.authed(s.removeRelation))
	mux.HandleFunc("PUT /api/objects/{id}/pins", s.authed(s.replacePins))
	mux.HandleFunc("POST /api/records", s.authed(s.createRecord))
	mux.HandleFunc("GET /api/records/{id}", s.authed(s.getRecord))
	mux.HandleFunc("PATCH /api/records/{id}", s.authed(s.updateRecord))
	mux.HandleFunc("GET /api/photos/{id}", s.authed(s.getPhoto))
	mux.HandleFunc("GET /api/photos/{id}/regions", s.authed(s.listRegions))
	mux.HandleFunc("POST /api/photos/{id}/regions", s.authed(s.addRegions))
	mux.HandleFunc("DELETE /api/regions/{id}", s.authed(s.deleteRegion))
	mux.HandleFunc("GET /api/search", s.authed(s.search))
	mux.HandleFunc("GET /api/users", s.authed(s.listUsers))
	mux.HandleFunc("GET /api/categories", s.authed(s.listCategories))
	mux.HandleFunc("POST /api/categories", s.authed(s.saveCategory))
	mux.HandleFunc("PATCH /api/categories/{name}", s.authed(s.setCategoryCommon))
	mux.HandleFunc("GET /api/templates", s.authed(s.getTemplate))
	mux.HandleFunc("POST /api/templates", s.authed(s.saveTemplate))
	mux.HandleFunc("GET /api/todos", s.authed(s.listTodos))
	mux.HandleFunc("POST /api/todos", s.authed(s.createTodo))
	mux.HandleFunc("POST /api/todos/{id}/done", s.authed(s.finishTodo))
	mux.HandleFunc("POST /api/todos/{id}/reopen", s.authed(s.reopenTodo))
	mux.HandleFunc("PUT /api/objects/{id}/watch", s.authed(s.setWatch))
	mux.HandleFunc("POST /api/tags", s.authed(s.createTags))
	return withOriginCheck(mux)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	in.Username = strings.TrimSpace(in.Username)

	u, hash, err := s.store.UserCredentials(r.Context(), in.Username)
	if err != nil || u.Disabled || !auth.VerifyPassword(hash, in.Password) {
		writeError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "无法创建会话")
		return
	}
	expiresAt := time.Now().Add(sessionTTL).UnixMilli()
	if err := s.store.CreateSession(r.Context(), u.ID, tokenHash, expiresAt); err != nil {
		writeError(w, http.StatusInternalServerError, "无法创建会话")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = s.store.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, currentUser(r))
}

func (s *Server) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "请先登录")
			return
		}
		u, err := s.store.SessionUser(r.Context(), auth.HashToken(c.Value), time.Now().UnixMilli())
		if err != nil {
			writeError(w, http.StatusUnauthorized, "登录已失效，请重新登录")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	}
}

func currentUser(r *http.Request) store.User {
	u, _ := r.Context().Value(userKey{}).(store.User)
	return u
}

// withOriginCheck rejects cross-site writes. SameSite=Lax plus this host check
// covers the app without a separate CSRF token.
func withOriginCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !sameOrigin(r) {
				writeError(w, http.StatusForbidden, "跨站请求被拒绝")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func sameOrigin(r *http.Request) bool {
	source := r.Header.Get("Origin")
	if source == "" {
		source = r.Header.Get("Referer")
	}
	if source == "" {
		return true
	}
	u, err := url.Parse(source)
	return err == nil && u.Host == r.Host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
