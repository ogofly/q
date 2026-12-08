package api

import (
	"net/http"

	"q/internal/store"
)

func (s *Server) getTemplate(w http.ResponseWriter, r *http.Request) {
	t, err := s.store.Template(r.Context(), r.URL.Query().Get("scope"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) saveTemplate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Scope  string         `json:"scope"`
		Common *[]store.Field `json:"common"`
		Recent *[]store.Field `json:"recent"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	t, err := s.store.SaveTemplate(r.Context(), in.Scope, in.Common, in.Recent)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) listTodos(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "mine"
	}
	objectID := r.URL.Query().Get("object")
	if objectID != "" {
		filter = "object"
	}
	todos, err := s.store.ListTodos(r.Context(), filter, currentUser(r).ID, objectID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if todos == nil {
		todos = []store.Todo{}
	}
	writeJSON(w, http.StatusOK, todos)
}

func (s *Server) createTodo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text           string   `json:"text"`
		To             string   `json:"to"`
		Due            string   `json:"due"`
		Action         string   `json:"action"`
		TargetObjectID string   `json:"targetObjectId"`
		ObjectIDs      []string `json:"objectIds"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	todo, err := s.store.CreateTodo(r.Context(), currentUser(r).ID, store.TodoInput{
		Text: in.Text, To: in.To, Due: in.Due, Action: in.Action,
		TargetObjectID: in.TargetObjectID, ObjectIDs: in.ObjectIDs,
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, todo)
}

func (s *Server) finishTodo(w http.ResponseWriter, r *http.Request) {
	s.setTodoDone(w, r, true)
}

func (s *Server) reopenTodo(w http.ResponseWriter, r *http.Request) {
	s.setTodoDone(w, r, false)
}

func (s *Server) setTodoDone(w http.ResponseWriter, r *http.Request, done bool) {
	todo, err := s.store.SetTodoDone(r.Context(), r.PathValue("id"), currentUser(r).ID, done)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (s *Server) setWatch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		On bool `json:"on"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.store.SetWatch(r.Context(), r.PathValue("id"), currentUser(r).ID, in.On); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
