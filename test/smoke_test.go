package test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"slice-consulting/internal/api"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"slice-consulting/internal/store"
	"slice-consulting/internal/ws"
)

func setupTestServer(t *testing.T) *httptest.Server {
	dbPath := t.TempDir() + "/test.db"
	database, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })

	dataDir := t.TempDir()
	filesystem := store.NewFilesystem(dataDir)
	sessions := store.NewSessionTracker(30 * time.Second)
	jwtService := auth.NewJWTService("test-secret-for-smoke-test-32b!", 15*time.Minute)
	authMw := auth.NewMiddleware(jwtService, database.DB)
	relay := ws.NewRelay(sessions)

	fileHandler := api.NewFileHandler(filesystem, sessions)
	_ = relay

	database.CreateUser("smoke-user", "smoke@test.com", "Smoke User", "")

	r := chi.NewRouter()
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Route("/api", func(r chi.Router) {
		r.Use(authMw.RequireAuth)
		r.Post("/files/*", fileHandler.CreateFile)
		r.Get("/files/*", fileHandler.ReadFile)
		r.Put("/files/*", fileHandler.UpdateFile)
		r.Delete("/files/*", fileHandler.DeleteFile)
	})

	return httptest.NewServer(r)
}

func TestSmokeFullFlow(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	jwtService := auth.NewJWTService("test-secret-for-smoke-test-32b!", 15*time.Minute)
	token, _ := jwtService.GenerateAccessToken("smoke-user", "smoke@test.com")

	client := srv.Client()

	// 1. Health check
	resp, err := client.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("health check: expected 200, got %d", resp.StatusCode)
	}

	// 2. Create a file
	req, _ := http.NewRequest("POST", srv.URL+"/api/files/users/smoke-user/test.md", strings.NewReader("# Smoke Test\n\nThis is a test.\n"))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 201 {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("create: expected 201, got %d: %s", resp.StatusCode, body)
	}
	etag := resp.Header.Get("ETag")

	// 3. Read the file back
	req, _ = http.NewRequest("GET", srv.URL+"/api/files/users/smoke-user/test.md", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "# Smoke Test\n\nThis is a test.\n" {
		t.Errorf("read: content mismatch: %q", body)
	}

	// 4. Update with ETag
	req, _ = http.NewRequest("PUT", srv.URL+"/api/files/users/smoke-user/test.md", strings.NewReader("# Updated\n"))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("If-Match", etag)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("update: expected 200, got %d", resp.StatusCode)
	}

	// 5. Update with stale ETag should fail
	req, _ = http.NewRequest("PUT", srv.URL+"/api/files/users/smoke-user/test.md", strings.NewReader("# Stale\n"))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("If-Match", etag)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 409 {
		t.Fatalf("stale update: expected 409, got %d", resp.StatusCode)
	}

	// 6. Delete
	req, _ = http.NewRequest("DELETE", srv.URL+"/api/files/users/smoke-user/test.md", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 204 {
		t.Fatalf("delete: expected 204, got %d", resp.StatusCode)
	}
}
