package main

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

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
		apiKey := os.Getenv("SLICE_API_KEY")
		if apiKey == "" {
			log.Fatal("SLICE_API_KEY environment variable required for MCP mode")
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
			log.Fatalf("SLICE_API_KEY not recognized")
		}

		filesystem := store.NewFilesystem(dataDir)
		searchSvc := search.New(dataDir)
		storeAdapter := mcp.NewFilesystemAdapter(filesystem)
		searchAdapter := mcp.NewSearchAdapter(searchSvc)
		scopedStore := mcp.NewScopedStore(storeAdapter, user.ID)
		scopedSearch := mcp.NewScopedSearcher(searchAdapter, user.ID)
		mcpSrv := mcp.NewServer(scopedStore, scopedSearch, apiKey)
		log.Printf("MCP server started for user %s (%s)", user.Email, user.ID)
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
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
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

	r.Get("/api/auth/google/login", func(w http.ResponseWriter, r *http.Request) {
		state := r.URL.Query().Get("state")
		http.Redirect(w, r, oauthSvc.GoogleLoginURL(state), http.StatusTemporaryRedirect)
	})
	r.Get("/api/auth/github/login", func(w http.ResponseWriter, r *http.Request) {
		state := r.URL.Query().Get("state")
		http.Redirect(w, r, oauthSvc.GitHubLoginURL(state), http.StatusTemporaryRedirect)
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
			_ = database.CreateUser("dev-user", "dev@localhost", "Ivan Chen", "")
			// Bootstrap the team spaces the dev user should land in.
			personalID, _ := database.EnsurePersonalSpace("dev-user")
			_ = database.UpdateSpaceName(personalID, "Ivan space")
			_ = spaces.EnsureDirs(dataDir, personalID)

			_ = database.EnsureSharedSpace("slice-consulting", "Slice Consulting", "dev-user")
			_ = spaces.WriteSeedIfEmpty(dataDir, "slice-consulting", spaces.SliceConsultingSeed())

			// Initialize legacy vault directories for backward compat.
			filesystem.InitVault("users/dev-user")
			os.MkdirAll(dataDir+"/shared", 0755)
			http.Redirect(w, r, "http://localhost:5173?access_token="+token+"&refresh_token=dev-refresh", http.StatusTemporaryRedirect)
		})
		log.Println("DEV_MODE enabled — /api/auth/dev-login available")
	}

	r.Get("/ws", relay.HandleWebSocket)
	r.Get("/ws/*", relay.HandleWebSocket)

	r.Route("/api", func(r chi.Router) {
		r.Use(authMw.RequireAuth)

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
			scriptPath := filepath.Join("scripts", "build_graph.py")
			cmd := exec.Command("python3", scriptPath, dataDir, scope)
			return cmd.CombinedOutput()
		}
		go func() {
			out, err := buildGraph("users/dev-user")
			if err != nil {
				log.Printf("Graph build on startup failed: %v\n%s", err, out)
			} else {
				log.Printf("Graph built on startup: %s", out)
			}
		}()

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
			q := r.URL.Query().Get("q")
			if q == "" {
				http.Error(w, `{"error":"query required"}`, http.StatusBadRequest)
				return
			}
			mode := r.URL.Query().Get("mode")
			if mode == "" {
				mode = "bfs"
			}
			graphPath := filepath.Join(dataDir, "graphify-out", "graph.json")
			args := []string{"query", q, "--graph", graphPath}
			if mode == "dfs" {
				args = append(args, "--dfs")
			}
			cmd := exec.Command("graphify", args...)
			output, err := cmd.Output()
			if err != nil {
				// Fall back to basic search
				http.Error(w, `{"error":"query failed"}`, http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"result": string(output)})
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
