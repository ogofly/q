package api

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"q/internal/store"
)

func (s *Server) listObjects(w http.ResponseWriter, r *http.Request) {
	var objects []store.Object
	var err error
	if r.URL.Query().Get("watch") == "1" {
		objects, err = s.store.ListWatchedObjects(r.Context(), currentUser(r).ID)
	} else {
		objects, err = s.store.ListObjects(r.Context(), r.URL.Query().Get("kind"), r.URL.Query().Get("category"))
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	if objects == nil {
		objects = []store.Object{}
	}
	writeJSON(w, http.StatusOK, objects)
}

func (s *Server) createObject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind     string     `json:"kind"`
		Category string     `json:"category"`
		Name     string     `json:"name"`
		TagID    string     `json:"tagId"`
		KV       []store.KV `json:"kv"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	o, err := s.store.CreateObject(r.Context(), store.ObjectInput{
		Kind: in.Kind, Category: in.Category, Name: in.Name, TagID: in.TagID,
		KV: in.KV, UserID: currentUser(r).ID,
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (s *Server) getObject(w http.ResponseWriter, r *http.Request) {
	o, err := s.store.GetObject(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) updateObject(w http.ResponseWriter, r *http.Request) {
	var patch store.ObjectPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	o, err := s.store.UpdateObject(r.Context(), r.PathValue("id"), currentUser(r).ID, patch)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	objects, err := s.store.SearchObjects(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		s.fail(w, err)
		return
	}
	if objects == nil {
		objects = []store.Object{}
	}
	writeJSON(w, http.StatusOK, objects)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if users == nil {
		users = []store.User{}
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := s.store.ListCategories(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	if categories == nil {
		categories = []store.Category{}
	}
	writeJSON(w, http.StatusOK, categories)
}

func (s *Server) saveCategory(w http.ResponseWriter, r *http.Request) {
	var in store.Category
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	c, err := s.store.SaveCategory(r.Context(), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) setCategoryCommon(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Common bool `json:"common"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.store.SetCategoryCommon(r.Context(), r.PathValue("name"), in.Common); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	var bad store.BadRequest
	switch {
	case errors.As(err, &bad):
		writeError(w, http.StatusBadRequest, bad.Msg)
	case errors.Is(err, store.ErrObjectNotFound), errors.Is(err, store.ErrUserNotFound),
		errors.Is(err, store.ErrRecordNotFound), errors.Is(err, store.ErrPhotoNotFound),
		errors.Is(err, store.ErrRegionNotFound), errors.Is(err, store.ErrTodoNotFound), errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrTagTaken):
		writeError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("api request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "服务器错误")
	}
}
