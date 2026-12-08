package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"q/internal/store"
)

const (
	maxPhotoSize = 20 << 20
	maxPhotos    = 10
)

var photoIDPattern = regexp.MustCompile(`^P[0-9a-f]{16}$`)

func (s *Server) createRecord(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxPhotoSize*maxPhotos)+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "上传内容过大或格式错误")
		return
	}
	defer r.MultipartForm.RemoveAll()

	var in struct {
		IdempotencyKey string        `json:"idempotencyKey"`
		Title          string        `json:"title"`
		KV             []store.KV    `json:"kv"`
		ObjectIDs      []string      `json:"objectIds"`
		TemplateScope  string        `json:"templateScope"`
		FieldKeys      []store.Field `json:"fieldKeys"`
		CompleteTodoID string        `json:"completeTodoId"`
		NewObjects     []struct {
			Kind     string     `json:"kind"`
			Category string     `json:"category"`
			Name     string     `json:"name"`
			TagID    string     `json:"tagId"`
			KV       []store.KV `json:"kv"`
		} `json:"newObjects"`
		NextTodo *struct {
			Text           string   `json:"text"`
			To             string   `json:"to"`
			Due            string   `json:"due"`
			Action         string   `json:"action"`
			TargetObjectID string   `json:"targetObjectId"`
			ObjectIDs      []string `json:"objectIds"`
		} `json:"nextTodo"`
	}
	dec := json.NewDecoder(strings.NewReader(r.FormValue("payload")))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	// A retried submit returns the first record and ignores the re-uploaded files.
	if in.IdempotencyKey != "" {
		rec, ok, err := s.store.RecordByKey(r.Context(), in.IdempotencyKey)
		if err != nil {
			s.fail(w, err)
			return
		}
		if ok {
			writeJSON(w, http.StatusOK, rec)
			return
		}
	}

	files := r.MultipartForm.File["photos"]
	metas, written, err := s.savePhotos(files)
	if err != nil {
		removeFiles(written)
		s.fail(w, err)
		return
	}
	newObjects := make([]store.ObjectInput, 0, len(in.NewObjects))
	for _, draft := range in.NewObjects {
		newObjects = append(newObjects, store.ObjectInput{
			Kind: draft.Kind, Category: draft.Category, Name: draft.Name, TagID: draft.TagID, KV: draft.KV,
		})
	}
	var nextTodo *store.TodoInput
	if in.NextTodo != nil {
		nextTodo = &store.TodoInput{
			Text: in.NextTodo.Text, To: in.NextTodo.To, Due: in.NextTodo.Due,
			Action: in.NextTodo.Action, TargetObjectID: in.NextTodo.TargetObjectID,
			ObjectIDs: in.NextTodo.ObjectIDs,
		}
	}
	rec, err := s.store.CreateRecord(r.Context(), store.RecordInput{
		Title: in.Title, KV: in.KV, ObjectIDs: in.ObjectIDs, NewObjects: newObjects,
		Photos: metas, IdempotencyKey: in.IdempotencyKey, UserID: currentUser(r).ID,
		TemplateScope: in.TemplateScope, FieldKeys: in.FieldKeys,
		CompleteTodoID: in.CompleteTodoID, NextTodo: nextTodo,
	})
	if err != nil {
		removeFiles(written)
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (s *Server) listObjectRecords(w http.ResponseWriter, r *http.Request) {
	records, err := s.store.ListObjectRecords(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	if records == nil {
		records = []store.Record{}
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) getRecord(w http.ResponseWriter, r *http.Request) {
	rec, err := s.store.GetRecord(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) updateRecord(w http.ResponseWriter, r *http.Request) {
	var patch store.RecordPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	rec, err := s.store.UpdateRecord(r.Context(), r.PathValue("id"), currentUser(r).ID, patch)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) getPhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !photoIDPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "图片不存在")
		return
	}
	photo, err := s.store.Photo(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	f, err := os.Open(filepath.Join(s.store.FilesDir(), id))
	if err != nil {
		writeError(w, http.StatusNotFound, "图片文件不存在")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", photo.Mime)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("ETag", `"`+photo.SHA256+`"`)
	http.ServeContent(w, r, id, time.UnixMilli(photo.CreatedAt), f)
}

func (s *Server) savePhotos(headers []*multipart.FileHeader) ([]store.PhotoMeta, []string, error) {
	if len(headers) > maxPhotos {
		return nil, nil, store.BadRequest{Msg: "一次最多 10 张图片"}
	}
	var metas []store.PhotoMeta
	var written []string
	for _, fh := range headers {
		meta, err := s.savePhoto(fh)
		if err != nil {
			return nil, written, err
		}
		metas = append(metas, meta)
		written = append(written, filepath.Join(s.store.FilesDir(), meta.ID))
	}
	return metas, written, nil
}

func (s *Server) savePhoto(fh *multipart.FileHeader) (store.PhotoMeta, error) {
	if fh.Size > maxPhotoSize {
		return store.PhotoMeta{}, store.BadRequest{Msg: "单张图片不能超过 20MB"}
	}
	src, err := fh.Open()
	if err != nil {
		return store.PhotoMeta{}, err
	}
	defer src.Close()

	head := make([]byte, 512)
	n, err := io.ReadFull(src, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return store.PhotoMeta{}, err
	}
	mime := http.DetectContentType(head[:n])
	if !strings.HasPrefix(mime, "image/") {
		return store.PhotoMeta{}, store.BadRequest{Msg: "只支持图片文件"}
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return store.PhotoMeta{}, err
	}

	id := store.NewID("P")
	path := filepath.Join(s.store.FilesDir(), id)
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return store.PhotoMeta{}, err
	}
	hash := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(dst, hash), io.LimitReader(src, maxPhotoSize+1))
	closeErr := dst.Close()
	if copyErr != nil {
		os.Remove(path)
		return store.PhotoMeta{}, copyErr
	}
	if closeErr != nil {
		os.Remove(path)
		return store.PhotoMeta{}, closeErr
	}
	if size > maxPhotoSize {
		os.Remove(path)
		return store.PhotoMeta{}, store.BadRequest{Msg: "单张图片不能超过 20MB"}
	}
	return store.PhotoMeta{ID: id, Mime: mime, Size: size, SHA256: hex.EncodeToString(hash.Sum(nil))}, nil
}

func removeFiles(paths []string) {
	for _, path := range paths {
		os.Remove(path)
	}
}
