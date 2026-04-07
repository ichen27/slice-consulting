package auth

import (
	"testing"
)

func TestNewOAuthServiceCreatesProviders(t *testing.T) {
	cfg := OAuthConfig{
		GoogleClientID:     "google-id",
		GoogleClientSecret: "google-secret",
		GitHubClientID:     "github-id",
		GitHubClientSecret: "github-secret",
		RedirectBaseURL:    "http://localhost:8080",
	}

	svc := NewOAuthService(cfg)
	if svc == nil {
		t.Fatal("NewOAuthService returned nil")
	}
	if svc.google == nil {
		t.Error("Google provider not configured")
	}
	if svc.github == nil {
		t.Error("GitHub provider not configured")
	}
}
