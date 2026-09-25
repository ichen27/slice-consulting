package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"slice-consulting/internal/agent"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"slice-consulting/internal/llm"
	"slice-consulting/internal/mcp"
	"slice-consulting/internal/search"
	"slice-consulting/internal/store"
)

type ChatHandler struct {
	db        *sql.DB
	fs        *store.Filesystem
	search    *search.Search
	jwtSecret string
}

func NewChatHandler(db *sql.DB, fs *store.Filesystem, searchSvc *search.Search, jwtSecret string) *ChatHandler {
	return &ChatHandler{db: db, fs: fs, search: searchSvc, jwtSecret: jwtSecret}
}

func (h *ChatHandler) userID(r *http.Request) string {
	c := auth.GetClaims(r.Context())
	if c == nil {
		return ""
	}
	return c.UserID
}

func (h *ChatHandler) ListThreads(w http.ResponseWriter, r *http.Request) {
	uid := h.userID(r)
	if uid == "" {
		http.Error(w, `{"error":"unauth"}`, http.StatusUnauthorized)
		return
	}
	threads, err := agent.ListThreads(h.db, uid)
	if err != nil {
		http.Error(w, `{"error":"list"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(threads)
}

func (h *ChatHandler) CreateThread(w http.ResponseWriter, r *http.Request) {
	uid := h.userID(r)
	if uid == "" {
		http.Error(w, `{"error":"unauth"}`, http.StatusUnauthorized)
		return
	}
	t, err := agent.CreateThread(h.db, uid)
	if err != nil {
		http.Error(w, `{"error":"create"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func (h *ChatHandler) RenameThread(w http.ResponseWriter, r *http.Request) {
	uid := h.userID(r)
	id := chi.URLParam(r, "id")
	var body struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"bad json"}`, http.StatusBadRequest)
		return
	}
	if err := agent.RenameThread(h.db, uid, id, body.Title); err != nil {
		http.Error(w, `{"error":"rename"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ChatHandler) DeleteThread(w http.ResponseWriter, r *http.Request) {
	uid := h.userID(r)
	id := chi.URLParam(r, "id")
	if err := agent.DeleteThread(h.db, uid, id); err != nil {
		http.Error(w, `{"error":"delete"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ChatHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	uid := h.userID(r)
	id := chi.URLParam(r, "id")
	if _, err := agent.GetThread(h.db, uid, id); err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	msgs, err := agent.ListMessages(h.db, id)
	if err != nil {
		http.Error(w, `{"error":"list"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msgs)
}

// SendMessage streams an agent turn back to the client over SSE.
func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	uid := h.userID(r)
	if uid == "" {
		http.Error(w, `{"error":"unauth"}`, http.StatusUnauthorized)
		return
	}
	provider, model, err := llm.Resolve(h.db, uid, h.jwtSecret)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}
	h.sendWithProvider(w, r, provider, model)
}

// sendWithProvider is the inner implementation factored out so tests can inject
// a fake provider without seeding encrypted settings.
func (h *ChatHandler) sendWithProvider(w http.ResponseWriter, r *http.Request, provider llm.Provider, model string) {
	uid := h.userID(r)
	id := chi.URLParam(r, "id")
	if _, err := agent.GetThread(h.db, uid, id); err != nil {
		http.Error(w, `{"error":"thread not found"}`, http.StatusNotFound)
		return
	}
	var body struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `{"error":"bad json"}`, http.StatusBadRequest)
		return
	}
	if body.Content == "" {
		http.Error(w, `{"error":"empty"}`, http.StatusBadRequest)
		return
	}

	existing, _ := agent.ListMessages(h.db, id)
	history := []llm.Message{{Role: llm.RoleSystem, Content: systemPrompt(uid)}}
	for _, m := range existing {
		history = append(history, llm.Message{
			Role: m.Role, Content: m.Content,
			ToolCalls: m.ToolCalls, ToolCallID: m.ToolCallID,
		})
	}
	userMsg := llm.Message{Role: llm.RoleUser, Content: body.Content}
	history = append(history, userMsg)

	if _, err := agent.AppendMessage(h.db, id, userMsg); err != nil {
		http.Error(w, `{"error":"persist"}`, http.StatusInternalServerError)
		return
	}
	if len(existing) == 0 {
		_ = agent.AutoTitle(h.db, id, body.Content)
	}

	storeAdapter := mcp.NewFilesystemAdapter(h.fs)
	searchAdapter := mcp.NewSearchAdapter(h.search)
	extraRoots := []string{}
	memberships, membershipErr := (&db.Database{DB: h.db}).ListUserSpaces(uid)
	if membershipErr != nil {
		http.Error(w, "workspace access unavailable", http.StatusInternalServerError)
		return
	}
	for _, space := range memberships {
		extraRoots = append(extraRoots, "spaces/"+space.ID)
	}
	scopedStore := mcp.NewScopedStore(storeAdapter, uid, extraRoots...)
	scopedSearch := mcp.NewScopedSearcher(searchAdapter, uid, extraRoots...)
	toolset := agent.BuildToolset(scopedStore, scopedSearch)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Connection", "keep-alive")
	flusher, _ := w.(http.Flusher)
	writeEvent := func(eventName string, payload any) {
		b, _ := json.Marshal(payload)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, string(b))
		if flusher != nil {
			flusher.Flush()
		}
	}

	events := agent.Run(r.Context(), agent.RunInput{
		Provider: provider, Model: model, Tools: toolset, History: history,
	})
	for ev := range events {
		switch ev.Type {
		case agent.EventTextDelta:
			writeEvent("text_delta", map[string]string{"delta": ev.TextDelta})
		case agent.EventToolCall:
			writeEvent("tool_call", ev.ToolCall)
		case agent.EventToolResult:
			writeEvent("tool_result", ev.ToolResult)
		case agent.EventMessage:
			if ev.Message != nil && (ev.Message.Role == llm.RoleAssistant || ev.Message.Role == llm.RoleTool) {
				_, _ = agent.AppendMessage(h.db, id, *ev.Message)
			}
		case agent.EventEnd:
			writeEvent("end", map[string]any{})
		case agent.EventError:
			writeEvent("error", map[string]string{"error": ev.Error})
		}
	}
}

func systemPrompt(userID string) string {
	return fmt.Sprintf(`You are the Slice assistant, a workspace-aware agent embedded in the user's local-first knowledge base.

You have tools to list, read, write, create, delete, and search files in the user's vault. Their private vault is rooted at "users/%s"; the team-wide shared tree is at "shared". Prefer reading before writing so you can use the returned etag as 'if_match'.

Be concise. When the user asks you to change a file, make the change and summarize it in one short paragraph afterward.`, userID)
}
