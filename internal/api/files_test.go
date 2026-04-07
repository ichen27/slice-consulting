package api

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"slice-consulting/internal/auth"
	"slice-consulting/internal/store"
)

func setupTestFileHandler(t *testing.T) (*FileHandler, *auth.JWTService, string) {
	root := t.TempDir()
	fs := store.NewFilesystem(root)
	sessions := store.NewSessionTracker(30 * time.Second)
	jwt := auth.NewJWTService("test-secret-key-at-least-32-bytes!", 15*time.Minute)

	h := NewFileHandler(fs, sessions)
	return h, jwt, root
}

func addAuth(req *http.Request, jwt *auth.JWTService, userID string) {
	token, _ := jwt.GenerateAccessToken(userID, userID+"@test.com")
	req.Header.Set("Authorization", "Bearer "+token)
}

func TestCreateAndReadFile(t *testing.T) {
	h, jwt, _ := setupTestFileHandler(t)
	mw := auth.NewMiddleware(jwt, nil)

	body := strings.NewReader("# Hello World\n")
	req := httptest.NewRequest("POST", "/api/files/users/u1/hello.md", body)
	addAuth(req, jwt, "u1")
	rec := httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.CreateFile)).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("expected ETag header")
	}

	req = httptest.NewRequest("GET", "/api/files/users/u1/hello.md", nil)
	addAuth(req, jwt, "u1")
	rec = httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.ReadFile)).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	content, _ := io.ReadAll(rec.Result().Body)
	if string(content) != "# Hello World\n" {
		t.Errorf("content mismatch: %q", content)
	}
	if rec.Header().Get("ETag") != etag {
		t.Error("ETag mismatch on read")
	}
}

func TestUpdateFileWithETag(t *testing.T) {
	h, jwt, _ := setupTestFileHandler(t)
	mw := auth.NewMiddleware(jwt, nil)

	body := strings.NewReader("# Original\n")
	req := httptest.NewRequest("POST", "/api/files/users/u1/doc.md", body)
	addAuth(req, jwt, "u1")
	rec := httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.CreateFile)).ServeHTTP(rec, req)
	etag := rec.Header().Get("ETag")

	body = strings.NewReader("# Updated\n")
	req = httptest.NewRequest("PUT", "/api/files/users/u1/doc.md", body)
	req.Header.Set("If-Match", etag)
	addAuth(req, jwt, "u1")
	rec = httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.UpdateFile)).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	body = strings.NewReader("# Stale\n")
	req = httptest.NewRequest("PUT", "/api/files/users/u1/doc.md", body)
	req.Header.Set("If-Match", etag)
	addAuth(req, jwt, "u1")
	rec = httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.UpdateFile)).ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409 for stale ETag, got %d", rec.Code)
	}
}

func TestUpdateLockedFileReturns409(t *testing.T) {
	h, jwt, _ := setupTestFileHandler(t)
	mw := auth.NewMiddleware(jwt, nil)

	body := strings.NewReader("# Doc\n")
	req := httptest.NewRequest("POST", "/api/files/users/u1/locked.md", body)
	addAuth(req, jwt, "u1")
	rec := httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.CreateFile)).ServeHTTP(rec, req)

	h.sessions.Add("users/u1/locked.md", "client-1")

	body = strings.NewReader("# Updated\n")
	req = httptest.NewRequest("PUT", "/api/files/users/u1/locked.md", body)
	addAuth(req, jwt, "u1")
	rec = httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.UpdateFile)).ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected 409 for locked file, got %d", rec.Code)
	}
}

func TestUploadFile(t *testing.T) {
	h, jwt, root := setupTestFileHandler(t)
	mw := auth.NewMiddleware(jwt, nil)

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, _ := writer.CreateFormFile("file", "article.pdf")
	part.Write([]byte("fake pdf content"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/files/users/u1/raw/articles/article.pdf/upload", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	addAuth(req, jwt, "u1")
	rec := httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.UploadFile)).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	fullPath := root + "/users/u1/raw/articles/article.pdf"
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		t.Error("uploaded file not found on disk")
	}
}
