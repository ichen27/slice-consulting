package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slice-consulting/internal/store"
	"testing"
)

func TestCreateFilePreservesExistingContent(t *testing.T) {
	root := t.TempDir()
	fs := store.NewFilesystem(root)
	fs.WriteFile("shared/note.md", []byte("keep this"), "")
	adapter := NewFilesystemAdapter(fs)
	if adapter.CreateFile("shared/note.md") == nil {
		t.Fatal("create overwrote existing content")
	}
	got, _, _ := fs.ReadFile("shared/note.md")
	if string(got) != "keep this" {
		t.Fatal("existing file changed")
	}
}
func TestUploadDecodesBinaryAndRejectsMalformedBase64(t *testing.T) {
	root := t.TempDir()
	srv := NewServer(NewFilesystemAdapter(store.NewFilesystem(root)), nil, "key")
	params := json.RawMessage(`{"name":"upload-file","arguments":{"path":"shared/file.bin","content":"AAEC/w=="}}`)
	if _, err := srv.handleToolsCall(params); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "shared/file.bin"))
	if err != nil || string(got) != string([]byte{0, 1, 2, 255}) {
		t.Fatalf("not decoded: %v %v", got, err)
	}
	params = json.RawMessage(`{"name":"upload-file","arguments":{"path":"shared/bad.bin","content":"%%%"}}`)
	if _, err := srv.handleToolsCall(params); err == nil {
		t.Fatal("accepted invalid base64")
	}
}
func TestScopedStoreRejectsTraversalBeforeDelegating(t *testing.T) {
	fs := store.NewFilesystem(t.TempDir())
	fs.WriteFile("users/bob/secret.md", []byte("secret"), "")
	scoped := NewScopedStore(NewFilesystemAdapter(fs), "alice")
	if _, _, err := scoped.ReadFile("users/alice/../bob/secret.md"); err == nil {
		t.Fatal("traversal escaped identity")
	}
}
