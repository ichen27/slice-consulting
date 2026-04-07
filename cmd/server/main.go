package main

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"slice-consulting/internal/api"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"slice-consulting/internal/graph"
	"slice-consulting/internal/mcp"
	"slice-consulting/internal/search"
	"slice-consulting/internal/store"
	"slice-consulting/internal/ws"
)

func main() {
	// MCP mode: serve JSON-RPC 2.0 over stdio
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		apiKey := os.Getenv("SLICE_API_KEY")
		if apiKey == "" {
			log.Fatal("SLICE_API_KEY environment variable required for MCP mode")
		}
		dataDir := envOr("DATA_DIR", "./data")
		filesystem := store.NewFilesystem(dataDir)
		searchSvc := search.New(dataDir)
		storeAdapter := mcp.NewFilesystemAdapter(filesystem)
		searchAdapter := mcp.NewSearchAdapter(searchSvc)
		mcpSrv := mcp.NewServer(storeAdapter, searchAdapter, apiKey)
		mcpSrv.Serve(bufio.NewReader(os.Stdin), os.Stdout)
		return
	}

	port := envOr("PORT", "8080")
	dataDir := envOr("DATA_DIR", "./data")
	dbPath := envOr("DB_PATH", "./slice.db")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production-at-least-32!")

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	filesystem := store.NewFilesystem(dataDir)
	sessions := store.NewSessionTracker(30 * time.Second)
	jwtService := auth.NewJWTService(jwtSecret, 15*time.Minute)
	authMw := auth.NewMiddleware(jwtService, database.DB)
	relay := ws.NewRelay(sessions)

	fileHandler := api.NewFileHandler(filesystem, sessions)
	searchSvc := search.New(dataDir)

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			cleaned := sessions.CleanupStale()
			for _, filePath := range cleaned {
				filesystem.RemoveLockfile(filePath)
				log.Printf("Cleaned up stale session for %s", filePath)
			}
		}
	}()

	oauthSvc := auth.NewOAuthService(auth.OAuthConfig{
		GoogleClientID:     envOr("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: envOr("GOOGLE_CLIENT_SECRET", ""),
		GitHubClientID:     envOr("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: envOr("GITHUB_CLIENT_SECRET", ""),
		RedirectBaseURL:    envOr("BASE_URL", "http://localhost:"+port),
	})

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:" + port},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "If-Match"},
		ExposedHeaders:   []string{"ETag"},
		AllowCredentials: true,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Get("/api/auth/google/login", func(w http.ResponseWriter, r *http.Request) {
		state := r.URL.Query().Get("state")
		http.Redirect(w, r, oauthSvc.GoogleLoginURL(state), http.StatusTemporaryRedirect)
	})
	r.Get("/api/auth/github/login", func(w http.ResponseWriter, r *http.Request) {
		state := r.URL.Query().Get("state")
		http.Redirect(w, r, oauthSvc.GitHubLoginURL(state), http.StatusTemporaryRedirect)
	})

	r.Get("/ws", relay.HandleWebSocket)

	r.Route("/api", func(r chi.Router) {
		r.Use(authMw.RequireAuth)

		r.Get("/files/*", func(w http.ResponseWriter, r *http.Request) {
			path := chi.URLParam(r, "*")
			if path == "" || path == "/" {
				fileHandler.ListFiles(w, r)
				return
			}
			if len(path) > 7 && path[len(path)-7:] == "/status" {
				fileHandler.FileStatus(w, r)
				return
			}
			fileHandler.ReadFile(w, r)
		})
		r.Post("/files/*/upload", fileHandler.UploadFile)
		r.Post("/files/*", fileHandler.CreateFile)
		r.Put("/files/*", fileHandler.UpdateFile)
		r.Delete("/files/*", fileHandler.DeleteFile)

		graphBuilder := graph.NewBuilder(dataDir)
		r.Get("/graph", func(w http.ResponseWriter, r *http.Request) {
			scope := r.URL.Query().Get("scope")
			if scope == "" {
				scope = "."
			}
			g, err := graphBuilder.Build(scope)
			if err != nil {
				http.Error(w, `{"error":"graph build failed"}`, http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(g)
		})

		r.Get("/search", func(w http.ResponseWriter, r *http.Request) {
			query := r.URL.Query().Get("q")
			scope := r.URL.Query().Get("scope")
			if scope == "" {
				scope = "."
			}
			results, err := searchSvc.Search(query, scope)
			if err != nil {
				http.Error(w, `{"error":"search failed"}`, http.StatusInternalServerError)
				return
			}
			if results == nil {
				results = []search.Result{}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(results)
		})
	})

	webDir := envOr("WEB_DIR", "./web/dist")
	if _, err := os.Stat(webDir); err == nil {
		r.Handle("/*", http.FileServer(http.Dir(webDir)))
	}

	log.Printf("Slice Consulting server starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
