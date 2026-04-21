package agent

import (
	"path/filepath"
	"testing"

	"slice-consulting/internal/db"
	"slice-consulting/internal/llm"
)

func openTempDB(t *testing.T) *db.Database {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestThreadsCRUDAndMessages(t *testing.T) {
	d := openTempDB(t)

	th, err := CreateThread(d.DB, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if th.Title != "New chat" {
		t.Errorf("title=%q", th.Title)
	}

	if _, err := AppendMessage(d.DB, th.ID, llm.Message{Role: llm.RoleUser, Content: "hello world"}); err != nil {
		t.Fatal(err)
	}
	if err := AutoTitle(d.DB, th.ID, "hello world"); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendMessage(d.DB, th.ID, llm.Message{
		Role:      llm.RoleAssistant,
		Content:   "hi!",
		ToolCalls: []llm.ToolCall{{ID: "c1", Name: "list_files", Args: []byte(`{"dir":"users/u1"}`)}},
	}); err != nil {
		t.Fatal(err)
	}

	msgs, err := ListMessages(d.DB, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 {
		t.Fatalf("want 2 msgs, got %d", len(msgs))
	}
	if msgs[1].ToolCalls[0].Name != "list_files" {
		t.Errorf("tool call lost: %+v", msgs[1])
	}

	threads, err := ListThreads(d.DB, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 1 || threads[0].Title != "hello world" {
		t.Errorf("threads=%+v", threads)
	}

	if err := RenameThread(d.DB, "u1", th.ID, "renamed"); err != nil {
		t.Fatal(err)
	}
	got, _ := GetThread(d.DB, "u1", th.ID)
	if got.Title != "renamed" {
		t.Errorf("rename failed: %q", got.Title)
	}

	if err := DeleteThread(d.DB, "u1", th.ID); err != nil {
		t.Fatal(err)
	}
	threads, _ = ListThreads(d.DB, "u1")
	if len(threads) != 0 {
		t.Errorf("thread not deleted")
	}
}

func TestGetThreadCrossUserForbidden(t *testing.T) {
	d := openTempDB(t)
	th, _ := CreateThread(d.DB, "u1")
	if _, err := GetThread(d.DB, "u2", th.ID); err == nil {
		t.Error("expected cross-user GetThread to fail")
	}
}
