package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"strings"
	"testing"
)

func TestWorkspaceAccessBlocksOtherUsersAndRename(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.CreateUser("alice", "alice@example.test", "Alice", "")
	handler := workspaceAccess(database)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/api/files/users/alice/note.md", "", 204},
		{"GET", "/api/files/.", "", 200},
		{"GET", "/api/files/users/bob/secret.md", "", 403},
		{"GET", "/api/files/shared/../users/bob/secret.md", "", 403},
		{"PATCH", "/api/files/shared/note.md", `{"new_path":"users/bob/note.md"}`, 403},
		{"GET", "/api/search?scope=spaces/private&q=secret", "", 403},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: "alice"}))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("%s got %d want %d", tc.path, w.Code, tc.status)
		}
	}
}
func TestSPAHistoryFallbackDoesNotMaskMissingAssets(t *testing.T) {
	root := t.TempDir()
	if err := writeIndex(root); err != nil {
		t.Fatal(err)
	}
	handler := spaHandler(root)
	for _, tc := range []struct {
		path   string
		status int
	}{{"/w/engineering", 200}, {"/missing.js", 404}, {"/api/missing", 404}} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s got %d", tc.path, w.Code)
		}
	}
}

func writeIndex(root string) error {
	return os.WriteFile(filepath.Join(root, "index.html"), []byte("<!doctype html><title>EKB</title>"), 0600)
}
