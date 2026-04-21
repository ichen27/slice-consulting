package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"slice-consulting/internal/agent"
	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
	"slice-consulting/internal/llm"
	"slice-consulting/internal/search"
	"slice-consulting/internal/store"
)

// monkey-patch-style approach: expose a hook for tests to substitute a fake provider.
// Simpler: construct a thread, seed settings with a fake provider via injected Resolve.
// We'll do an end-to-end against an in-memory router using a fake Resolve indirect.

type fakeProv struct{}

func (f *fakeProv) Name() string { return "fake" }
func (f *fakeProv) Chat(ctx context.Context, req llm.ChatRequest) (<-chan llm.Event, error) {
	ch := make(chan llm.Event, 4)
	ch <- llm.Event{Type: llm.EventTextDelta, TextDelta: "Hi "}
	ch <- llm.Event{Type: llm.EventTextDelta, TextDelta: "there"}
	ch <- llm.Event{Type: llm.EventEnd}
	close(ch)
	return ch, nil
}

func TestChatSendMessageSSE(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	// Seed a user (required for scoped vault paths).
	_ = database.CreateUser("u1", "u@t", "U", "")

	// Seed user_llm_settings manually with a bogus provider, then override Resolve
	// by intercepting at the test boundary: swap in a test handler that uses our fake.
	fs := store.NewFilesystem(dir)
	srch := search.New(dir)

	// Create a thread directly.
	th, err := agent.CreateThread(database.DB, "u1")
	if err != nil {
		t.Fatal(err)
	}

	// Use a minimal test-only handler that skips Resolve and plugs in fakeProv.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := auth.WithClaims(r.Context(), &auth.Claims{UserID: "u1"})
		ch := &ChatHandler{db: database.DB, fs: fs, search: srch, jwtSecret: "x"}
		// craft request context manually
		r = r.WithContext(ctx)
		ch.sendWithProvider(w, r, &fakeProv{}, "test-model")
	})

	r := chi.NewRouter()
	r.Route("/api/chat/threads/{id}", func(r chi.Router) {
		r.Post("/messages", handler)
	})

	body, _ := json.Marshal(map[string]string{"content": "hello"})
	req := httptest.NewRequest("POST", "/api/chat/threads/"+th.ID+"/messages", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != 200 {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}
	out, _ := io.ReadAll(rr.Body)
	s := string(out)
	if !strings.Contains(s, "event: text_delta") {
		t.Errorf("no text_delta event: %s", s)
	}
	if !strings.Contains(s, "event: end") {
		t.Errorf("no end event: %s", s)
	}

	msgs, _ := agent.ListMessages(database.DB, th.ID)
	if len(msgs) != 2 {
		t.Fatalf("want 2 msgs persisted, got %d", len(msgs))
	}
	if msgs[1].Role != llm.RoleAssistant || !strings.Contains(msgs[1].Content, "Hi there") {
		t.Errorf("assistant msg not persisted: %+v", msgs[1])
	}
}
