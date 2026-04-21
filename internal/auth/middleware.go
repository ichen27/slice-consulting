package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"strings"
)

type contextKey string

const claimsKey contextKey = "claims"

type Middleware struct {
	jwt *JWTService
	db  *sql.DB
}

func NewMiddleware(jwt *JWTService, db *sql.DB) *Middleware {
	return &Middleware{jwt: jwt, db: db}
}

func GetClaims(ctx context.Context) *Claims {
	claims, _ := ctx.Value(claimsKey).(*Claims)
	return claims
}

// WithClaims is a helper for tests and non-middleware paths that need to
// attach a Claims value to a context.
func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, c)
}

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := m.jwt.ValidateAccessToken(tokenStr)
			if err != nil {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		if m.db != nil && strings.HasPrefix(authHeader, "ApiKey ") {
			key := strings.TrimPrefix(authHeader, "ApiKey ")
			hash := sha256.Sum256([]byte(key))
			keyHash := hex.EncodeToString(hash[:])

			var userID, email string
			err := m.db.QueryRow(`
				SELECT u.id, u.email FROM api_keys ak
				JOIN users u ON ak.user_id = u.id
				WHERE ak.key_hash = ?
			`, keyHash).Scan(&userID, &email)
			if err != nil {
				http.Error(w, `{"error":"invalid API key"}`, http.StatusUnauthorized)
				return
			}

			claims := &Claims{UserID: userID, Email: email}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		http.Error(w, `{"error":"authorization required"}`, http.StatusUnauthorized)
	})
}
