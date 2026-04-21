package agent

import (
	"context"
	"encoding/json"
	"testing"

	"slice-consulting/internal/llm"
	"slice-consulting/internal/mcp"
)

type memStore struct {
	files map[string][]byte
}

func (m *memStore) ReadFile(path string) ([]byte, string, error) {
	b, ok := m.files[path]
	if !ok {
		return nil, "", &notFound{path}
	}
	return b, "etag-1", nil
}

func (m *memStore) WriteFile(path string, data []byte, ifMatch string) (string, error) {
	m.files[path] = data
	return "etag-2", nil
}

func (m *memStore) CreateFile(path string) error {
	if _, ok := m.files[path]; ok {
		return &alreadyExists{path}
	}
	m.files[path] = []byte{}
	return nil
}

func (m *memStore) DeleteFile(path string) error {
	delete(m.files, path)
	return nil
}

func (m *memStore) ListFiles(dir string) ([]mcp.FileEntry, error) {
	var out []mcp.FileEntry
	for p := range m.files {
		out = append(out, mcp.FileEntry{Path: p, Name: p})
	}
	return out, nil
}

func (m *memStore) IsLocked(path string) bool { return false }

type memSearcher struct{}

func (memSearcher) Search(q, scope string) ([]mcp.SearchResult, error) {
	return []mcp.SearchResult{{Path: "hit.md", Line: 1, Snippet: q, Score: 1}}, nil
}

type notFound struct{ p string }

func (e *notFound) Error() string { return "not found: " + e.p }

type alreadyExists struct{ p string }

func (e *alreadyExists) Error() string { return "exists: " + e.p }

func TestToolsetListReadWrite(t *testing.T) {
	store := &memStore{files: map[string][]byte{"users/u/a.md": []byte("hi")}}
	scoped := mcp.NewScopedStore(store, "u")
	searcher := mcp.NewScopedSearcher(memSearcher{}, "u")
	ts := BuildToolset(scoped, searcher)

	ctx := context.Background()

	out, isErr := ts.Exec(ctx, llm.ToolCall{Name: "list_files", Args: json.RawMessage(`{"dir":"users/u"}`)})
	if isErr {
		t.Fatalf("list_files err: %s", out)
	}
	if !contains(out, "a.md") {
		t.Errorf("list missing a.md: %s", out)
	}

	out, isErr = ts.Exec(ctx, llm.ToolCall{Name: "read_file", Args: json.RawMessage(`{"path":"users/u/a.md"}`)})
	if isErr {
		t.Fatalf("read err: %s", out)
	}
	if !contains(out, `"content":"hi"`) {
		t.Errorf("read: %s", out)
	}

	out, isErr = ts.Exec(ctx, llm.ToolCall{Name: "write_file", Args: json.RawMessage(`{"path":"users/u/b.md","content":"new"}`)})
	if isErr {
		t.Fatalf("write err: %s", out)
	}
	if string(store.files["users/u/b.md"]) != "new" {
		t.Error("file not written")
	}

	out, isErr = ts.Exec(ctx, llm.ToolCall{Name: "search", Args: json.RawMessage(`{"query":"x"}`)})
	if isErr {
		t.Fatalf("search err: %s", out)
	}
	if !contains(out, "hit.md") {
		t.Errorf("search: %s", out)
	}

	// forbidden path -> isError
	_, isErr = ts.Exec(ctx, llm.ToolCall{Name: "read_file", Args: json.RawMessage(`{"path":"users/other/secret.md"}`)})
	if !isErr {
		t.Error("expected forbidden path to be a tool error")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
