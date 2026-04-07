package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
)

func setupTestSpaceHandler(t *testing.T) (*SpaceHandler, *auth.JWTService) {
	database, err := db.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })

	database.CreateUser("u1", "user1@test.com", "User 1", "")
	database.CreateUser("u2", "user2@test.com", "User 2", "")

	jwt := auth.NewJWTService("test-secret-key-at-least-32-bytes!", 15*time.Minute)
	h := NewSpaceHandler(database)
	return h, jwt
}

func TestCreateAndListSpaces(t *testing.T) {
	h, jwt := setupTestSpaceHandler(t)
	mw := auth.NewMiddleware(jwt, nil)

	body := strings.NewReader(`{"name":"Engineering","slug":"engineering"}`)
	req := httptest.NewRequest("POST", "/api/spaces", body)
	req.Header.Set("Content-Type", "application/json")
	addAuth(req, jwt, "u1")
	rec := httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.CreateSpace)).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest("GET", "/api/spaces", nil)
	addAuth(req, jwt, "u1")
	rec = httptest.NewRecorder()
	mw.RequireAuth(http.HandlerFunc(h.ListSpaces)).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var spaces []map[string]interface{}
	json.NewDecoder(rec.Body).Decode(&spaces)
	if len(spaces) != 1 {
		t.Errorf("expected 1 space, got %d", len(spaces))
	}
}
