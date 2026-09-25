package api

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"strings"
	"testing"
)

func TestCreateSpaceRejectsTraversalAndSupportsUnicodeNames(t *testing.T) {
	root := t.TempDir()
	database, err := db.Open(filepath.Join(root, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.CreateUser("alice", "alice@example.test", "Alice", "")
	handler := NewDashboardHandler(database, nil, filepath.Join(root, "data"))
	for _, body := range []string{`{"name":"Outside","slug":"../../outside"}`, `{"name":"Hidden","slug":".hidden"}`, `{"name":"   "}`} {
		req := httptest.NewRequest("POST", "/api/spaces", strings.NewReader(body))
		req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: "alice"}))
		w := httptest.NewRecorder()
		handler.CreateSpace(w, req)
		if w.Code != 400 {
			t.Errorf("%s got %d", body, w.Code)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "outside")); !os.IsNotExist(err) {
		t.Fatal("path escaped")
	}
	req := httptest.NewRequest("POST", "/api/spaces", strings.NewReader(`{"name":"研发笔记"}`))
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: "alice"}))
	w := httptest.NewRecorder()
	handler.CreateSpace(w, req)
	if w.Code != 201 {
		t.Fatalf("unicode workspace failed: %s", w.Body.String())
	}
	var result map[string]string
	json.Unmarshal(w.Body.Bytes(), &result)
	if result["id"] == "" {
		t.Fatal("empty generated ID")
	}
}
