package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"testing"
	"time"
)

func TestOAuthStateAndCallback(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	jwt := auth.NewJWTService("test-secret-at-least-thirty-two-bytes", time.Hour)
	calls := 0
	flow := loginFlow{database: database, jwt: jwt, dataDir: t.TempDir(), provider: "github", enabled: true, loginURL: func(s string) string { return "https://provider.example/auth?state=" + s }, exchange: func(ctx context.Context, code string) (*auth.OAuthUserInfo, error) {
		calls++
		return &auth.OAuthUserInfo{Provider: "github", ProviderID: "123", Name: "Sample", Email: "sample@example.test"}, nil
	}}
	bad := httptest.NewRecorder()
	flow.callback(bad, httptest.NewRequest("GET", "/callback?code=abc&state=forged", nil))
	if bad.Code != 400 || calls != 0 {
		t.Fatal("forged state reached provider")
	}
	start := httptest.NewRecorder()
	flow.start(start, httptest.NewRequest("GET", "/login?state=attacker", nil))
	if start.Code != http.StatusTemporaryRedirect {
		t.Fatal(start.Code)
	}
	u, _ := url.Parse(start.Header().Get("Location"))
	state := u.Query().Get("state")
	if state == "" || state == "attacker" {
		t.Fatal("caller controlled state")
	}
	req := httptest.NewRequest("GET", "/callback?code=abc&state="+state, nil)
	for _, cookie := range start.Result().Cookies() {
		req.AddCookie(cookie)
	}
	result := httptest.NewRecorder()
	flow.callback(result, req)
	if result.Code != http.StatusTemporaryRedirect || calls != 1 {
		t.Fatalf("callback failed %d %s", result.Code, result.Body.String())
	}
	redirect, _ := url.Parse(result.Header().Get("Location"))
	claims, err := jwt.ValidateAccessToken(redirect.Query().Get("access_token"))
	if err != nil || claims.Email != "sample@example.test" {
		t.Fatalf("invalid session: %+v %v", claims, err)
	}
	roots, err := userRoots(database, claims.UserID)
	if err != nil || len(roots) != 3 {
		t.Fatalf("personal space not initialized: %v %v", roots, err)
	}
}
func TestUnconfiguredOAuthDoesNotRedirect(t *testing.T) {
	f := loginFlow{}
	w := httptest.NewRecorder()
	f.start(w, httptest.NewRequest("GET", "/login", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
