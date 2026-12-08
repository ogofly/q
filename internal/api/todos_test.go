package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"q/internal/store"
)

func TestTemplatesTodosAndWatchAPI(t *testing.T) {
	h, _ := testHandler(t)
	_, cookie := doLogin(t, h, "liumin", "q-demo-2026")

	created := authedRequest(t, h, cookie, http.MethodPost, "/api/objects", `{"kind":"case","name":"调试事项"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create object = %d", created.Code)
	}
	var obj store.Object
	if err := json.Unmarshal(created.Body.Bytes(), &obj); err != nil {
		t.Fatal(err)
	}

	scope := `rec|case|调试`
	tpl := authedRequest(t, h, cookie, http.MethodPost, "/api/templates",
		`{"scope":"`+scope+`","common":[{"key":"客户"},{"key":"需求","color":"#BFDBFE"}]}`)
	if tpl.Code != http.StatusOK {
		t.Fatalf("save template = %d %s", tpl.Code, tpl.Body.String())
	}
	got := authedRequest(t, h, cookie, http.MethodGet, "/api/templates?scope="+scope, "")
	if got.Code != http.StatusOK {
		t.Fatalf("get template = %d", got.Code)
	}
	var template store.Template
	if err := json.Unmarshal(got.Body.Bytes(), &template); err != nil || len(template.Common) != 2 {
		t.Fatalf("template = %+v (%v)", template, err)
	}

	todoResp := authedRequest(t, h, cookie, http.MethodPost, "/api/todos",
		`{"text":"调试设备","to":"`+obj.CreatedBy+`","objectIds":["`+obj.ID+`"]}`)
	if todoResp.Code != http.StatusCreated {
		t.Fatalf("create todo = %d %s", todoResp.Code, todoResp.Body.String())
	}
	var todo store.Todo
	if err := json.Unmarshal(todoResp.Body.Bytes(), &todo); err != nil {
		t.Fatal(err)
	}
	mine := authedRequest(t, h, cookie, http.MethodGet, "/api/todos?filter=mine", "")
	if mine.Code != http.StatusOK {
		t.Fatalf("list todos = %d", mine.Code)
	}
	var todos []store.Todo
	if err := json.Unmarshal(mine.Body.Bytes(), &todos); err != nil || len(todos) != 1 {
		t.Fatalf("todos = %+v (%v)", todos, err)
	}
	done := authedRequest(t, h, cookie, http.MethodPost, "/api/todos/"+todo.ID+"/done", "")
	if done.Code != http.StatusOK {
		t.Fatalf("done = %d", done.Code)
	}
	var finished store.Todo
	if err := json.Unmarshal(done.Body.Bytes(), &finished); err != nil || !finished.Done {
		t.Fatalf("finished = %+v (%v)", finished, err)
	}

	watch := authedRequest(t, h, cookie, http.MethodPut, "/api/objects/"+obj.ID+"/watch", `{"on":true}`)
	if watch.Code != http.StatusNoContent {
		t.Fatalf("watch = %d", watch.Code)
	}
	watched := authedRequest(t, h, cookie, http.MethodGet, "/api/objects?watch=1", "")
	if watched.Code != http.StatusOK {
		t.Fatalf("watched = %d", watched.Code)
	}
	var list []store.Object
	if err := json.Unmarshal(watched.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("watched list = %+v (%v)", list, err)
	}
}
