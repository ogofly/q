package store

import (
	"context"
	"testing"
)

func TestRecordUpdatesRecentTemplate(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	scope := RecordScope("item", "路灯控制器", "调试")
	rec, err := s.CreateRecord(ctx, RecordInput{
		Title: "调试", ObjectIDs: []string{},
		NewObjects: []ObjectInput{{Kind: "item", Name: "设备"}},
		KV: []KV{
			{Key: "故障", Value: "无法联网"},
			{Key: "结果", Value: "通过", Color: "#BBF7D0"},
			{Key: "", Value: "自由文字"},
		},
		TemplateScope: scope, UserID: u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := s.Template(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	if len(tpl.Recent) != 2 || tpl.Recent[0].Key != "故障" || tpl.Recent[1].Color != "#BBF7D0" {
		t.Fatalf("recent = %+v", tpl.Recent)
	}

	// A photo-only record must not clear the recent template.
	if _, err := s.CreateRecord(ctx, RecordInput{
		ObjectIDs:     rec.ObjectIDs,
		Photos:        []PhotoMeta{{ID: "P0123456789abcdef", Mime: "image/png", Size: 1, SHA256: "x"}},
		TemplateScope: scope, UserID: u.ID,
	}); err != nil {
		t.Fatal(err)
	}
	tpl, _ = s.Template(ctx, scope)
	if len(tpl.Recent) != 2 {
		t.Fatalf("recent cleared by photo-only record: %+v", tpl.Recent)
	}
}

func TestCommonTemplateCanBeSetAndCleared(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	scope := NewObjectScope("case", "设备调试")
	common := []Field{{Key: "客户"}, {Key: "调试需求", Color: "#BFDBFE"}}
	if _, err := s.SaveTemplate(ctx, scope, &common, nil); err != nil {
		t.Fatal(err)
	}
	tpl, err := s.Template(ctx, scope)
	if err != nil || len(tpl.Common) != 2 {
		t.Fatalf("template = %+v %v", tpl, err)
	}
	empty := []Field{}
	if _, err := s.SaveTemplate(ctx, scope, &empty, nil); err != nil {
		t.Fatal(err)
	}
	tpl, _ = s.Template(ctx, scope)
	if len(tpl.Common) != 0 {
		t.Fatalf("common not cleared: %+v", tpl.Common)
	}
}

func TestTodoLifecycleAndWatches(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	obj, err := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "调试事项", UserID: u.ID})
	if err != nil {
		t.Fatal(err)
	}
	watched, err := s.ListWatchedObjects(ctx, u.ID)
	if err != nil || len(watched) != 1 || watched[0].ID != obj.ID {
		t.Fatalf("case creator should watch: %+v %v", watched, err)
	}
	if err := s.SetWatch(ctx, obj.ID, u.ID, false); err != nil {
		t.Fatal(err)
	}
	watched, _ = s.ListWatchedObjects(ctx, u.ID)
	if len(watched) != 0 {
		t.Fatalf("watch not removed: %+v", watched)
	}

	todo, err := s.CreateTodo(ctx, u.ID, TodoInput{Text: "调试设备", To: u.ID, ObjectIDs: []string{obj.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if len(todo.Objects) != 1 || todo.Objects[0].ID != obj.ID {
		t.Fatalf("todo objects = %+v", todo.Objects)
	}
	mine, err := s.ListTodos(ctx, "mine", u.ID, "")
	if err != nil || len(mine) != 1 {
		t.Fatalf("mine = %+v %v", mine, err)
	}
	byObject, err := s.ListTodos(ctx, "object", u.ID, obj.ID)
	if err != nil || len(byObject) != 1 {
		t.Fatalf("by object = %+v %v", byObject, err)
	}
	done, err := s.SetTodoDone(ctx, todo.ID, u.ID, true)
	if err != nil || !done.Done || done.DoneBy != u.ID {
		t.Fatalf("done = %+v %v", done, err)
	}
	reopened, err := s.SetTodoDone(ctx, todo.ID, u.ID, false)
	if err != nil || reopened.Done {
		t.Fatalf("reopened = %+v %v", reopened, err)
	}
}

func TestRecordCompletesTodoAndCreatesNext(t *testing.T) {
	s := mustOpen(t)
	ctx := context.Background()
	u := testUser(t, s)
	obj, _ := s.CreateObject(ctx, ObjectInput{Kind: "case", Name: "事项", UserID: u.ID})
	todo, err := s.CreateTodo(ctx, u.ID, TodoInput{Text: "收货", To: u.ID, ObjectIDs: []string{obj.ID}})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := s.CreateRecord(ctx, RecordInput{
		Title: "收货", ObjectIDs: []string{obj.ID},
		KV:             []KV{{Key: "外观", Value: "正常"}},
		CompleteTodoID: todo.ID,
		NextTodo:       &TodoInput{Text: "调试", To: u.ID},
		TemplateScope:  RecordScope("case", "", "收货"),
		UserID:         u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	old, err := s.GetTodo(ctx, todo.ID)
	if err != nil || !old.Done {
		t.Fatalf("completed todo = %+v %v", old, err)
	}
	todos, err := s.ListTodos(ctx, "mine", u.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	var next *Todo
	for i := range todos {
		if todos[i].Text == "调试" && !todos[i].Done {
			next = &todos[i]
		}
	}
	if next == nil {
		t.Fatalf("next todo missing: %+v", todos)
	}
	if len(next.Objects) != 1 || next.Objects[0].ID != obj.ID {
		t.Fatalf("next todo objects = %+v", next.Objects)
	}
	if len(rec.ObjectIDs) != 1 {
		t.Fatalf("record objects = %+v", rec.ObjectIDs)
	}
}
