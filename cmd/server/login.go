package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"slice-consulting/internal/spaces"
	"time"
)

// loginFlow is provider-independent so CSRF, identity persistence and session
// creation can be tested without sending requests to a real identity provider.
type loginFlow struct {
	database          *db.Database
	jwt               *auth.JWTService
	dataDir, provider string
	enabled, secure   bool
	loginURL          func(string) string
	exchange          func(context.Context, string) (*auth.OAuthUserInfo, error)
}

func (f loginFlow) cookieName() string { return "ekb_oauth_" + f.provider }
func (f loginFlow) start(w http.ResponseWriter, r *http.Request) {
	if !f.enabled {
		http.Error(w, "This sign-in provider is not configured", 503)
		return
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		http.Error(w, "Unable to begin sign-in", 500)
		return
	}
	state := hex.EncodeToString(random)
	http.SetCookie(w, &http.Cookie{Name: f.cookieName(), Value: state, Path: "/api/auth/" + f.provider, MaxAge: 300, HttpOnly: true, Secure: f.secure, SameSite: http.SameSiteLaxMode})
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, f.loginURL(state), http.StatusTemporaryRedirect)
}
func (f loginFlow) callback(w http.ResponseWriter, r *http.Request) {
	if !f.enabled {
		http.Error(w, "This sign-in provider is not configured", 503)
		return
	}
	cookie, err := r.Cookie(f.cookieName())
	state := r.URL.Query().Get("state")
	if err != nil || len(state) != 64 || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(state)) != 1 {
		http.Error(w, "Sign-in state is missing or expired; start sign-in again", 400)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: f.cookieName(), Value: "", Path: "/api/auth/" + f.provider, MaxAge: -1, HttpOnly: true, Secure: f.secure, SameSite: http.SameSiteLaxMode})
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Sign-in was not completed", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	info, err := f.exchange(ctx, code)
	if err != nil || info == nil || info.ProviderID == "" || info.Email == "" || info.Provider != f.provider {
		http.Error(w, "Identity provider could not complete sign-in", 502)
		return
	}
	user, err := f.database.GetUserByOAuth(f.provider, info.ProviderID)
	if err != nil {
		// Never silently link accounts solely because their email strings match.
		identityHash := sha256.Sum256([]byte(f.provider + ":" + info.ProviderID))
		id := fmt.Sprintf("oauth-%x", identityHash[:12])
		if err := f.database.CreateUser(id, info.Email, info.Name, info.AvatarURL); err != nil {
			http.Error(w, "Account could not be created; contact the workspace operator", 409)
			return
		}
		if err := f.database.UpsertOAuthAccount(id, f.provider, info.ProviderID); err != nil {
			http.Error(w, "Account could not be linked", 500)
			return
		}
		user, err = f.database.GetUser(id)
		if err != nil {
			http.Error(w, "Account could not be loaded", 500)
			return
		}
	}
	spaceID, err := f.database.EnsurePersonalSpace(user.ID)
	if err != nil {
		http.Error(w, "Workspace could not be initialized", 500)
		return
	}
	if err := spaces.EnsureDirs(f.dataDir, spaceID); err != nil {
		http.Error(w, "Workspace storage unavailable", 500)
		return
	}
	token, err := f.jwt.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		http.Error(w, "Session could not be created", 500)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, "/?access_token="+url.QueryEscape(token), http.StatusTemporaryRedirect)
}
