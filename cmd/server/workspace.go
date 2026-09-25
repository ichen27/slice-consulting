package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slice-consulting/internal/access"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"slice-consulting/internal/store"
	"strings"
)

func userRoots(database *db.Database, userID string) ([]string, error) {
	memberships, err := database.ListUserSpaces(userID)
	if err != nil {
		return nil, err
	}
	roots := []string{"users/" + userID, "shared"}
	for _, space := range memberships {
		roots = append(roots, "spaces/"+space.ID)
	}
	return roots, nil
}

// workspaceAccess applies the same path boundary before file, graph and search
// operations. A rename must authorize its destination as well as its source.
func workspaceAccess(database *db.Database) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := auth.GetClaims(r.Context())
			if claims == nil {
				http.Error(w, "authorization required", 401)
				return
			}
			roots, err := userRoots(database, claims.UserID)
			if err != nil {
				http.Error(w, "workspace access unavailable", 500)
				return
			}
			path := r.URL.Path
			if strings.HasPrefix(path, "/api/files/") {
				file := strings.TrimSuffix(strings.TrimPrefix(path, "/api/files/"), "/")
				if (file == "" || file == ".") && r.Method == "GET" {
					entries := []store.FileEntry{}
					for _, root := range roots {
						entries = append(entries, store.FileEntry{Path: root, Name: filepath.Base(root), IsDir: true})
					}
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(entries)
					return
				}
				if !access.Allowed(roots, file) {
					http.Error(w, "workspace path forbidden", 403)
					return
				}
				if r.Method == "PATCH" {
					body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
					if err != nil {
						http.Error(w, "invalid rename body", 400)
						return
					}
					r.Body = io.NopCloser(bytes.NewReader(body))
					var rename struct {
						NewPath string `json:"new_path"`
					}
					if json.Unmarshal(body, &rename) != nil || !access.Allowed(roots, rename.NewPath) {
						http.Error(w, "rename destination forbidden", 403)
						return
					}
				}
			}
			if path == "/api/search" || strings.HasPrefix(path, "/api/graph") {
				scope := r.URL.Query().Get("scope")
				if scope != "" && scope != "." && !access.Allowed(roots, scope) {
					http.Error(w, "workspace scope forbidden", 403)
					return
				}
				if strings.HasPrefix(path, "/api/graph") && (scope == "" || scope == ".") {
					q := r.URL.Query()
					q.Set("scope", "users/"+claims.UserID)
					r.URL.RawQuery = q.Encode()
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func spaHandler(root string) http.Handler {
	files := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(root, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || filepath.Ext(r.URL.Path) != "" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "index.html"))
	})
}
