# LLM Chat Sidebar Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a pluggable LLM provider layer (OpenAI/Anthropic/Ollama/LM Studio) and a workspace-aware chat sidebar that drives tool calls through existing MCP adapters.

**Architecture:** New `internal/llm` (provider abstraction) and `internal/agent` (tool-call loop + SQLite thread persistence) packages. New `/api/chat/*` SSE endpoints and `/api/settings/llm` endpoints. React `ChatSidebar` mounted in `DeepView` with streaming chat, tool-call cards, and settings.

**Tech Stack:** Go 1.26, chi, SQLite, standard net/http (SSE); React 18 + TypeScript + Vite.

---

## Task 1: DB migration — threads, messages, user_llm_settings

**Files:**
- Modify: `internal/db/db.go` (append three tables to the `migrate` schema + ALTER TABLE fallbacks)
- Test: `internal/db/db_test.go` (add a test inserting+selecting a thread)

Schema (added to `migrate`):
```sql
CREATE TABLE IF NOT EXISTS chat_threads (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT 'New chat',
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_chat_threads_user ON chat_threads(user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS chat_messages (
    id TEXT PRIMARY KEY,
    thread_id TEXT NOT NULL REFERENCES chat_threads(id) ON DELETE CASCADE,
    role TEXT NOT NULL,
    content TEXT NOT NULL,
    tool_calls TEXT,
    tool_call_id TEXT,
    created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_chat_messages_thread ON chat_messages(thread_id, created_at);

CREATE TABLE IF NOT EXISTS user_llm_settings (
    user_id TEXT PRIMARY KEY,
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    api_key_encrypted BLOB,
    base_url TEXT,
    updated_at INTEGER NOT NULL
);
```

Commit: `feat(db): add chat thread/message/settings tables`

---

## Task 2: `internal/llm` — core types and Provider interface

**Files:** Create `internal/llm/types.go`, `internal/llm/provider.go`.

Core types:
- `Role` enum: `RoleSystem`, `RoleUser`, `RoleAssistant`, `RoleTool`
- `Message { Role; Content string; ToolCalls []ToolCall; ToolCallID string }`
- `ToolSpec { Name string; Description string; Schema json.RawMessage }`
- `ToolCall { ID string; Name string; Args json.RawMessage }`
- `EventType` enum: `text_delta`, `tool_call`, `end`, `error`
- `Event { Type EventType; TextDelta string; ToolCall *ToolCall; Err error }`
- `ChatRequest { Model string; Messages []Message; Tools []ToolSpec }`
- `Provider` interface: `Name() string`; `Chat(ctx, ChatRequest) (<-chan Event, error)`

Commit: `feat(llm): provider interface and shared types`

---

## Task 3: `internal/llm` — OpenAI provider (also serves LM Studio)

**Files:** Create `internal/llm/openai.go`, `internal/llm/openai_test.go`.

`NewOpenAI(apiKey, baseURL string) Provider` — defaults baseURL to `https://api.openai.com/v1`. Implements `Chat` by POSTing to `{baseURL}/chat/completions` with `stream: true`, parsing SSE frames (`data: {...}\n\n`), translating each delta into an `Event`. Tool calls collected across chunks (OpenAI streams function call args in pieces) and emitted as a single `tool_call` Event when finalized by `finish_reason=tool_calls`.

Test: spin up `httptest.Server` returning canned SSE; assert channel emits `text_delta` ×N, `tool_call` ×1, `end`.

Commit: `feat(llm): OpenAI-compatible provider with streaming + tool calls`

---

## Task 4: `internal/llm` — Anthropic provider

**Files:** Create `internal/llm/anthropic.go`, `internal/llm/anthropic_test.go`.

`NewAnthropic(apiKey string) Provider`. Implements `Chat` by POSTing to `https://api.anthropic.com/v1/messages` with `stream: true` and headers `x-api-key`, `anthropic-version: 2023-06-01`. Parses event stream: `content_block_start`, `content_block_delta` (text_delta → text), `input_json_delta` → accumulated tool args, `message_stop` → end. System messages get lifted into the top-level `system` field, not the message list. Maps Anthropic `tool_use` blocks to our `ToolCall`.

Test: fake server with canned event stream.

Commit: `feat(llm): Anthropic provider with streaming + tool calls`

---

## Task 5: `internal/llm` — Ollama provider

**Files:** Create `internal/llm/ollama.go`, `internal/llm/ollama_test.go`.

`NewOllama(baseURL string) Provider` — default `http://localhost:11434`. POST to `{baseURL}/api/chat` with `stream: true`. Ollama streams NDJSON, not SSE. Tool calls come in `message.tool_calls` on a final chunk with `done: true`.

Commit: `feat(llm): Ollama provider with streaming + tool calls`

---

## Task 6: `internal/llm` — registry & AES-GCM key encryption

**Files:** Create `internal/llm/crypto.go`, `internal/llm/crypto_test.go`, `internal/llm/registry.go`.

`crypto.go`: HKDF-SHA256 derive a 32-byte key from `JWT_SECRET`; `Seal(plaintext []byte) ([]byte, error)` and `Open(ciphertext []byte) ([]byte, error)` using AES-GCM with 12-byte nonce prepended.

`registry.go`: `type Settings { Provider, Model, BaseURL string; APIKey string }`; `LoadSettings(db, userID) (*Settings, error)`; `SaveSettings(db, userID, s *Settings) error` (encrypts api_key on save, decrypts on load); `Resolve(db, userID, jwtSecret string) (Provider, string /*model*/, error)` — reads settings, falls back to env `OLLAMA_URL` if provider=ollama and no base_url set.

Commit: `feat(llm): settings encryption and provider resolution`

---

## Task 7: `internal/agent` — tool definitions

**Files:** Create `internal/agent/tools.go`, `internal/agent/tools_test.go`.

`BuildToolset(store *mcp.ScopedStore, searcher *mcp.ScopedSearcher) (specs []llm.ToolSpec, exec func(ctx, llm.ToolCall) (string, bool /*isError*/))`.

Tools: `list_files{dir}`, `read_file{path}`, `write_file{path, content, if_match?}`, `create_file{path}`, `delete_file{path}`, `search{query, scope?}`. Execute returns a JSON-encoded string plus isError bool. Forbidden-path and ETag-mismatch errors return isError=true with a descriptive message.

Test: for each tool, assert spec shape; for each, drive exec with a mock store and verify result JSON.

Commit: `feat(agent): tool definitions wrapping MCP adapters`

---

## Task 8: `internal/agent` — thread & message persistence

**Files:** Create `internal/agent/threads.go`, `internal/agent/threads_test.go`.

Functions:
- `CreateThread(db, userID string) (Thread, error)` — uuid id, title="New chat"
- `ListThreads(db, userID string) ([]Thread, error)`
- `RenameThread(db, userID, id, title string) error`
- `DeleteThread(db, userID, id string) error`
- `GetThread(db, userID, id string) (*Thread, error)`
- `ListMessages(db, threadID string) ([]Message, error)` — returns `[]llm.Message` + ids/timestamps (internal `StoredMessage`)
- `AppendMessage(db, threadID string, m llm.Message) (id string, err error)`
- `TouchThread(db, id string) error` — bump updated_at

UUIDs via `crypto/rand` (custom 16-byte hex, no new dep). Ownership checked on every read/write by joining on user_id.

Test: CRUD against temp SQLite.

Commit: `feat(agent): thread and message persistence`

---

## Task 9: `internal/agent` — tool-call loop

**Files:** Create `internal/agent/loop.go`, `internal/agent/loop_test.go`.

`type RunInput { Provider llm.Provider; Model string; Tools []llm.ToolSpec; ExecTool func(ctx, llm.ToolCall)(string,bool); History []llm.Message; MaxIterations int }`

`Run(ctx, in RunInput) (<-chan Event, error)`:

- Outer Event channel (`agent.Event` wraps `llm.Event` plus a `tool_result` variant carrying `{call_id, output, is_error}`).
- Loop: call `Provider.Chat` with current history; forward text_delta + tool_call events to output. When provider ends, if there were tool_calls: execute each via `ExecTool`, emit `tool_result` events, append assistant message (with tool_calls) + tool messages to history, iterate. When end with no tool_calls: emit `end`, close channel.
- Capped at `MaxIterations` (default 8) to prevent infinite loops.

Test: fake Provider scripted with (text → tool_call) then (text → end); fake ExecTool returning canned string; assert event order and final history accumulation.

Commit: `feat(agent): streaming tool-call loop`

---

## Task 10: `internal/api` — LLM settings handler

**Files:** Create `internal/api/settings_llm.go`, `internal/api/settings_llm_test.go`.

`NewLLMSettingsHandler(db *sql.DB, jwtSecret string)`.
- `GET /api/settings/llm` → `{ provider, model, base_url, has_api_key }` (never return plaintext key)
- `PUT /api/settings/llm` → accepts `{provider, model, base_url?, api_key?}`; empty api_key in body leaves existing; `"__clear__"` sentinel clears it.

Uses `auth.UserIDFromContext(r.Context())` for auth.

Commit: `feat(api): LLM settings endpoints`

---

## Task 11: `internal/api` — chat handler (SSE)

**Files:** Create `internal/api/chat.go`, `internal/api/chat_test.go`.

Handlers:
- `GET /api/chat/threads` — list
- `POST /api/chat/threads` — create, returns `{id, title, created_at}`
- `PATCH /api/chat/threads/{id}` — rename
- `DELETE /api/chat/threads/{id}` — delete
- `GET /api/chat/threads/{id}/messages` — list messages
- `POST /api/chat/threads/{id}/messages` — SSE stream

POST flow:
1. Read `{content: string}` from body
2. Resolve provider via `llm.Resolve`; 400 if missing settings
3. Append user message to SQLite
4. Build scoped MCP store/searcher for userID; build toolset
5. Run `agent.Run`; for each event: `fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, json-of-payload)`; `w.(http.Flusher).Flush()`
6. On end: persist final assistant message + tool messages
7. Set Content-Type: text/event-stream; Cache-Control: no-cache; X-Accel-Buffering: no

Test: end-to-end with a fake provider, assert SSE frames in response body.

Commit: `feat(api): chat thread and streaming message endpoints`

---

## Task 12: Wire routes in `cmd/server/main.go`

**Files:** Modify `cmd/server/main.go`.

In the authenticated `/api` route group, add:
```go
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
```

Commit: `feat: wire chat and LLM settings routes`

---

## Task 13: Frontend — SSE parser helper & API client

**Files:** Create `web/src/chat/api.ts`.

Exports: `listThreads`, `createThread`, `renameThread`, `deleteThread`, `listMessages`, `sendMessage(threadId, content, onEvent)`. `sendMessage` uses `fetch` with `ReadableStream.getReader()` + TextDecoder; parses `event: X\ndata: {...}\n\n` frames and invokes `onEvent({type, ...payload})`.

Also: `getLLMSettings`, `putLLMSettings`.

Commit: `feat(web/chat): api client and SSE reader`

---

## Task 14: Frontend — ChatSidebar components

**Files:** Create `web/src/chat/ChatSidebar.tsx`, `ThreadList.tsx`, `ChatView.tsx`, `MessageRow.tsx`, `ToolCallCard.tsx`, `chat.css`.

- `ChatSidebar` — collapsible right panel, header with thread selector dropdown + "new chat" button + settings gear.
- `ThreadList` — list threads, click to switch, context menu for rename/delete.
- `ChatView` — loads messages on thread change; input textarea at bottom; on submit calls `sendMessage(threadId, text, onEvent)` appending deltas to a live assistant message and tool-call cards for each tool_call/tool_result pair.
- `MessageRow` — user vs assistant styling.
- `ToolCallCard` — collapsible card showing tool name, args (JSON), result (collapsed by default). For `write_file` shows a "modified {path}" header.

Commit: `feat(web/chat): sidebar components`

---

## Task 15: Frontend — Settings panel

**Files:** Create `web/src/chat/LLMSettings.tsx`.

Form: provider dropdown (openai/anthropic/ollama/lmstudio); model text input; api_key password input (placeholder "•••• already set" if `has_api_key`); base_url input (shown for ollama/lmstudio). Save/Clear key buttons.

Commit: `feat(web/chat): LLM settings form`

---

## Task 16: Integrate sidebar into `DeepView`

**Files:** Modify `web/src/dashboard/DeepView.tsx` (add right-side `ChatSidebar`, toggle button in top bar, `localStorage` key `slice_chat_open`).

Commit: `feat(web): mount ChatSidebar in DeepView`

---

## Task 17: Smoke test the whole flow

**Files:** none (manual).

Run:
```bash
cd /Users/ivanchen/Projects/slice-consulting
make build
cd web && npm install && npm run build && cd ..
DEV_MODE=1 JWT_SECRET='test-secret-that-is-at-least-32-bytes-long-ok' ./server &
```

Open `http://localhost:5173`, log in via dev-login, open DeepView, click chat toggle, configure settings (Ollama with `llama3.2` is easiest if available; otherwise OpenAI key), send "list my files" and verify the agent lists them.

Commit: n/a
