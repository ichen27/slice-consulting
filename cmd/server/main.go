package main

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"slice-consulting/internal/access"
	"slice-consulting/internal/api"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/dashboard"
	"slice-consulting/internal/db"
	"slice-consulting/internal/graph"
	"slice-consulting/internal/mcp"
	"slice-consulting/internal/search"
	"slice-consulting/internal/spaces"
	"slice-consulting/internal/store"
	"slice-consulting/internal/ws"
)

func main() {
	// Admin: migrate legacy users/<id> + shared/ layout into spaces/<id>/notes/.
	// Idempotent. Run manually when ready: `./bin/server migrate-spaces`.
	if len(os.Args) > 1 && os.Args[1] == "migrate-spaces" {
		dataDir := envOr("DATA_DIR", "./data")
		dbPath := envOr("DB_PATH", "./slice.db")
		database, err := db.Open(dbPath)
		if err != nil {
			log.Fatalf("open db: %v", err)
		}
		defer database.Close()
		if err := spaces.MigrateLegacyLayout(database.DB, dataDir); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Println("migrate-spaces: done")
		return
	}

	// MCP mode: serve JSON-RPC 2.0 over stdio
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		apiKey := envOr("EKB_API_KEY", os.Getenv("SLICE_API_KEY"))
		if apiKey == "" {
			log.Fatal("EKB_API_KEY environment variable required for MCP mode")
		}
		dataDir := envOr("DATA_DIR", "./data")
		dbPath := envOr("DB_PATH", "./slice.db")

		database, err := db.Open(dbPath)
		if err != nil {
			log.Fatalf("Failed to open database: %v", err)
		}
		defer database.Close()

		user, err := database.GetUserByAPIKey(apiKey)
		if err != nil {
			log.Fatalf("API key not recognized")
		}

		filesystem := store.NewFilesystem(dataDir)
		searchSvc := search.New(dataDir)
		storeAdapter := mcp.NewFilesystemAdapter(filesystem)
		searchAdapter := mcp.NewSearchAdapter(searchSvc)
		roots, err := userRoots(database, user.ID)
		if err != nil {
			log.Fatal("workspace memberships unavailable")
		}
		scopedStore := mcp.NewScopedStore(storeAdapter, user.ID, roots[2:]...)
		scopedSearch := mcp.NewScopedSearcher(searchAdapter, user.ID, roots[2:]...)
		mcpSrv := mcp.NewServer(scopedStore, scopedSearch, apiKey)
		log.Printf("MCP server started for user %s (%s)", user.Email, user.ID)
		mcpSrv.Serve(bufio.NewReader(os.Stdin), os.Stdout)
		return
	}

	port := envOr("PORT", "8080")
	host := envOr("HOST", "127.0.0.1")
	if os.Getenv("DEV_MODE") == "1" && host != "127.0.0.1" && host != "localhost" && host != "::1" {
		log.Fatal("DEV_MODE must bind to a loopback host")
	}
	dataDir := envOr("DATA_DIR", "./data")
	dbPath := envOr("DB_PATH", "./slice.db")
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" && os.Getenv("DEV_MODE") == "1" {
		jwtSecret = "local-demo-only-do-not-use-in-production"
	}
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters outside the local demo")
	}

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	filesystem := store.NewFilesystem(dataDir)
	sessions := store.NewSessionTracker(30 * time.Second)
	jwtDuration := 15 * time.Minute
	if os.Getenv("DEV_MODE") == "1" {
		jwtDuration = 24 * time.Hour
	}
	jwtService := auth.NewJWTService(jwtSecret, jwtDuration)
	authMw := auth.NewMiddleware(jwtService, database.DB)
	relay := ws.NewRelay(sessions)

	fileHandler := api.NewFileHandler(filesystem, sessions)
	tokenHandler := api.NewTokenHandler(database)
	searchSvc := search.New(dataDir)

	rebuildEngine := dashboard.NewEngine(dataDir, dashboard.NewLLMClient())
	dashboardHandler := api.NewDashboardHandler(database, rebuildEngine, dataDir)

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
	// Do not log request queries: OAuth redirects and WebSockets carry tokens.
	r.Use(middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Referrer-Policy", "no-referrer")
			next.ServeHTTP(w, r)
		})
	})
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:" + port},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "If-Match"},
		ExposedHeaders:   []string{"ETag"},
		AllowCredentials: true,
	}))

	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	googleEnabled := os.Getenv("GOOGLE_CLIENT_ID") != "" && os.Getenv("GOOGLE_CLIENT_SECRET") != ""
	githubEnabled := os.Getenv("GITHUB_CLIENT_ID") != "" && os.Getenv("GITHUB_CLIENT_SECRET") != ""
	googleLogin := loginFlow{database: database, jwt: jwtService, dataDir: dataDir, provider: "google", enabled: googleEnabled, secure: strings.HasPrefix(os.Getenv("BASE_URL"), "https://"), loginURL: oauthSvc.GoogleLoginURL, exchange: oauthSvc.GoogleCallback}
	githubLogin := loginFlow{database: database, jwt: jwtService, dataDir: dataDir, provider: "github", enabled: githubEnabled, secure: strings.HasPrefix(os.Getenv("BASE_URL"), "https://"), loginURL: oauthSvc.GitHubLoginURL, exchange: oauthSvc.GitHubCallback}
	r.Get("/api/auth/google/login", googleLogin.start)
	r.Get("/api/auth/google/callback", googleLogin.callback)
	r.Get("/api/auth/github/login", githubLogin.start)
	r.Get("/api/auth/github/callback", githubLogin.callback)
	r.Get("/api/auth/providers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]bool{"google": googleEnabled, "github": githubEnabled, "development": os.Getenv("DEV_MODE") == "1"})
	})

	// Dev bypass: issue a JWT for a fake dev user
	if os.Getenv("DEV_MODE") == "1" {
		r.Get("/api/auth/dev-login", func(w http.ResponseWriter, r *http.Request) {
			token, err := jwtService.GenerateAccessToken("dev-user", "dev@localhost")
			if err != nil {
				http.Error(w, `{"error":"token generation failed"}`, http.StatusInternalServerError)
				return
			}
			// Ensure the dev user row exists so FK constraints (e.g. spaces.created_by) hold.
			_ = database.CreateUser("dev-user", "dev@localhost", "Developer", "")
			// Bootstrap the team spaces the dev user should land in.
			personalID, _ := database.EnsurePersonalSpace("dev-user")
			_ = database.UpdateSpaceName(personalID, "Developer notes")
			_ = spaces.EnsureDirs(dataDir, personalID)

			_ = database.EnsureSharedSpace("engineering", "Engineering", "dev-user")
			_ = spaces.EnsureDirs(dataDir, "engineering")

			// Initialize legacy vault directories for backward compat.
			filesystem.InitVault("users/dev-user")
			os.MkdirAll(dataDir+"/shared", 0755)
			http.Redirect(w, r, "/?access_token="+token, http.StatusTemporaryRedirect)
		})
		log.Println("DEV_MODE enabled — /api/auth/dev-login available")
	}

	wsHandler := func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		claims, err := jwtService.ValidateAccessToken(token)
		if err != nil {
			http.Error(w, "authorization required", 401)
			return
		}
		roots, err := userRoots(database, claims.UserID)
		if err != nil || !access.Allowed(roots, r.URL.Query().Get("doc")) {
			http.Error(w, "workspace forbidden", 403)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host && origin != "https://"+r.Host {
			http.Error(w, "origin forbidden", 403)
			return
		}
		relay.HandleWebSocket(w, r)
	}
	r.Get("/ws", wsHandler)
	r.Get("/ws/*", wsHandler)

	r.Route("/api", func(r chi.Router) {
		r.Use(authMw.RequireAuth)
		r.Use(workspaceAccess(database))

		r.Get("/files/*", func(w http.ResponseWriter, r *http.Request) {
			path := chi.URLParam(r, "*")
			if path == "" || path == "/" || filesystem.IsDir(path) {
				fileHandler.ListFiles(w, r)
				return
			}
			if len(path) > 7 && path[len(path)-7:] == "/status" {
				fileHandler.FileStatus(w, r)
				return
			}
			fileHandler.ReadFile(w, r)
		})
		r.Post("/files/*", func(w http.ResponseWriter, r *http.Request) {
			path := chi.URLParam(r, "*")
			if len(path) > 7 && path[len(path)-7:] == "/upload" {
				fileHandler.UploadFile(w, r)
				return
			}
			if len(path) > 7 && path[len(path)-7:] == "/ingest" {
				fileHandler.IngestFile(w, r)
				return
			}
			fileHandler.CreateFile(w, r)
		})
		r.Put("/files/*", fileHandler.UpdateFile)
		r.Patch("/files/*", fileHandler.RenameFile)
		r.Delete("/files/*", func(w http.ResponseWriter, r *http.Request) {
			path := chi.URLParam(r, "*")
			if filesystem.IsDir(path) {
				fileHandler.DeleteDir(w, r)
				return
			}
			fileHandler.DeleteFile(w, r)
		})

		// Build graph on startup in background
		buildGraph := func(scope string) ([]byte, error) {
			graph, err := graph.NewBuilder(dataDir).Build(scope)
			if err != nil {
				return nil, err
			}
			return json.Marshal(graph)
		}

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

		r.Post("/graph/build", func(w http.ResponseWriter, r *http.Request) {
			scope := r.URL.Query().Get("scope")
			if scope == "" {
				scope = "users/dev-user"
			}
			out, err := buildGraph(scope)
			if err != nil {
				http.Error(w, `{"error":"graph build failed: `+string(out)+`"}`, http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(out)
		})

		r.Get("/graph/query", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Use scoped /api/search; external graph query is not enabled", http.StatusNotImplemented)
		})

		r.Get("/tokens", tokenHandler.List)
		r.Post("/tokens", tokenHandler.Create)
		r.Delete("/tokens/{id}", tokenHandler.Delete)

		chatHandler := api.NewChatHandler(database.DB, filesystem, searchSvc, jwtSecret)
		r.Get("/chat/threads", chatHandler.ListThreads)
		r.Post("/chat/threads", chatHandler.CreateThread)
		r.Patch("/chat/threads/{id}", chatHandler.RenameThread)
		r.Delete("/chat/threads/{id}", chatHandler.DeleteThread)
		r.Get("/chat/threads/{id}/messages", chatHandler.ListMessages)
		r.Post("/chat/threads/{id}/messages", chatHandler.SendMessage)

		llmSettingsHandler := api.NewLLMSettingsHandler(database.DB, jwtSecret)
		r.Get("/settings/llm", llmSettingsHandler.Get)
		r.Put("/settings/llm", llmSettingsHandler.Put)

		r.Get("/spaces", dashboardHandler.ListSpaces)
		r.Post("/spaces", dashboardHandler.CreateSpace)
		r.Get("/spaces/{id}", dashboardHandler.GetSpace)
		r.Get("/spaces/{id}/index/{kind}", dashboardHandler.GetIndex)
		r.Post("/spaces/{id}/rebuild", dashboardHandler.Rebuild)
		r.Get("/spaces/{id}/stats", dashboardHandler.Stats)

		r.Get("/search", func(w http.ResponseWriter, r *http.Request) {
			query := r.URL.Query().Get("q")
			scope := r.URL.Query().Get("scope")
			claims := auth.GetClaims(r.Context())
			roots, err := userRoots(database, claims.UserID)
			if err != nil {
				http.Error(w, "workspace access unavailable", 500)
				return
			}
			scoped := mcp.NewScopedSearcher(mcp.NewSearchAdapter(searchSvc), claims.UserID, roots[2:]...)
			results, err := scoped.Search(query, scope)
			if err != nil {
				http.Error(w, `{"error":"search failed"}`, http.StatusInternalServerError)
				return
			}
			if results == nil {
				results = []mcp.SearchResult{}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(results)
		})
	})

	webDir := envOr("WEB_DIR", "./web/dist")
	if _, err := os.Stat(webDir); err == nil {
		r.Handle("/*", spaHandler(webDir))
	}

	log.Printf("Enterprise Knowledge Base System listening on %s:%s", host, port)
	log.Fatal(http.ListenAndServe(host+":"+port, r))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
