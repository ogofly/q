package api

import (
	"net/http"
)

func (s *Server) createTags(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Count int `json:"count"`
	}
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if in.Count < 1 || in.Count > 100 {
		writeError(w, http.StatusBadRequest, "一次生成 1 到 100 个标签")
		return
	}
	codes, err := s.store.NextTagIDs(r.Context(), in.Count)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"codes": codes})
}
