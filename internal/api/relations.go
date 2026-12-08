package api

import (
	"net/http"

	"q/internal/store"
)

func (s *Server) addRelation(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OtherID string `json:"otherId"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.store.RelateObjects(r.Context(), r.PathValue("id"), in.OtherID); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removeRelation(w http.ResponseWriter, r *http.Request) {
	if err := s.store.UnrelateObjects(r.Context(), r.PathValue("id"), r.PathValue("other")); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) replacePins(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Pins []store.Pin `json:"pins"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	id := r.PathValue("id")
	if err := s.store.ReplacePins(r.Context(), id, currentUser(r).ID, in.Pins); err != nil {
		s.fail(w, err)
		return
	}
	o, err := s.store.GetObject(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Server) listRegions(w http.ResponseWriter, r *http.Request) {
	regions, err := s.store.PhotoRegions(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	if regions == nil {
		regions = []store.Region{}
	}
	writeJSON(w, http.StatusOK, regions)
}

func (s *Server) addRegions(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Regions []store.Region `json:"regions"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	added, err := s.store.AddPhotoRegions(r.Context(), r.PathValue("id"), currentUser(r).ID, in.Regions)
	if err != nil {
		s.fail(w, err)
		return
	}
	if added == nil {
		added = []store.Region{}
	}
	writeJSON(w, http.StatusCreated, added)
}

func (s *Server) deleteRegion(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeletePhotoRegion(r.Context(), r.PathValue("id"), currentUser(r).ID); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
