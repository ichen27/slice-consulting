# Slice — LLM Chat Sidebar Design

**Date:** 2026-04-21
**Status:** Approved, ready for implementation plan

## Goal

Add two capabilities to slice-consulting:

1. **Pluggable LLM backend** — connect to OpenAI, Anthropic, Ollama, or LM Studio from inside the app.
2. **Workspace-aware chat sidebar** — Cursor/Claude-style right-hand panel where the user chats with an agent that can read and write notes in their slice vault.

## Scope

In scope:

- Provider abstraction (`internal/llm`) with OpenAI, Anthropic, Ollama implementations (LM Studio is served via the OpenAI-compatible impl).
- Server-side agent loop (`internal/agent`) that invokes tools via the existing `internal/mcp` adapters (list, read, write, create, delete, search).
- SQLite persistence for chat threads and messages (`threads`, `messages`, `user_llm_settings` tables).
- HTTP endpoints: thread CRUD, message send with SSE streaming, per-user LLM settings.
- React sidebar: thread list, chat view with streaming, tool-call cards, diff viewer for proposed writes (auto-applied, shown for transparency), settings form.

Out of scope (explicitly deferred):

- Voice/meeting transcription.
- LLM-generated summaries on demand.
- Multi-user shared chat threads.
- Fine-grained tool permissioning UI (all tools enabled for all threads in v1).
- Token-cost metering.

## Architecture

### New Go packages

```
internal/
  llm/
    provider.go    Provider interface + shared types (Message, ToolSpec, Event)
    openai.go      OpenAI Chat Completions API (also serves LM Studio via base_url)
    anthropic.go   Anthropic Messages API
    ollama.go      Ollama /api/chat
    registry.go    ResolveProvider(userID, db, env) -> Provider
  agent/
    tools.go       Tool definitions that wrap mcp.ScopedStore + mcp.ScopedSearcher
    loop.go        Run(ctx, provider, threadID, userMsg) -> <-chan Event
    threads.go     SQLite CRUD for threads and messages
  api/
    chat.go        /api/chat/* handlers (SSE streaming)
    settings_llm.go /api/settings/llm GET/PUT
  db/
    migrations/
      003_llm.sql  threads, messages, user_llm_settings tables
```

### Provider interface

```go
type Provider interface {
    Name() string
    Chat(ctx context.Context, req ChatRequest) (<-chan Event, error)
}

type ChatRequest struct {
    Model    string
    Messages []Message
    Tools    []ToolSpec
    Stream   bool
}

type Event struct {
    Type       EventType  // "text_delta" | "tool_call" | "tool_result" | "end" | "error"
    TextDelta  string
    ToolCall   *ToolCall  // {ID, Name, Args}
    ToolResult *ToolResult
    Error      error
}
```

Each provider implementation handles its own wire format and normalizes to the shared `Event` stream. Tool-schema differences (OpenAI `tools`, Anthropic `tools`, Ollama `tools`) are normalized in `tools.go`.

### Agent loop

`agent.Run` drives the tool-call loop:

1. Load thread history from SQLite, append new user message.
2. Call `Provider.Chat` with full history + tool specs.
3. Stream provider events to the caller; for each `tool_call`, execute the tool synchronously against `internal/mcp` adapters, append `tool_result` to history, loop back to step 2.
4. On `end`, persist assistant message (with tool call trace) and return.

Tool catalog wrapping MCP adapters:

- `list_files(dir)` — list directory
- `read_file(path)` — read contents + ETag
- `write_file(path, content, if_match?)` — write/update (ETag-aware)
- `create_file(path)` — create empty
- `delete_file(path)` — delete
- `search(query, scope?)` — full-text search

All tools route through `mcp.ScopedStore` / `mcp.ScopedSearcher` with the authenticated user's ID so the agent inherits the same path authz the rest of the app uses.

### Provider resolution

`registry.ResolveProvider(userID, db, env)`:

1. Read `user_llm_settings` row for user (selected provider + model).
2. Instantiate the concrete provider: read API key from settings (decrypted) for cloud providers; for Ollama use the server env `OLLAMA_URL` default (user can override per-user).
3. Return Provider.

API keys in `user_llm_settings` are encrypted with a symmetric key derived from `JWT_SECRET` (AES-GCM). This keeps setup simple — no new env var — and leverages the existing required secret.

## Data flow

### Sending a message

```
Browser                   Go API                    Agent                 Provider         MCP adapters
   |                        |                         |                      |                  |
   |-- POST /threads/:id/messages (user text) ------> |                      |                  |
   |                        |-- agent.Run ----------> |                      |                  |
   |                        |                         |-- Provider.Chat ---> |                  |
   |                        | <-- SSE text_delta ---- | <-- text_delta ----- |                  |
   |<-- SSE text_delta -----|                         |                      |                  |
   |                        | <-- SSE tool_call ----- | <-- tool_call ------ |                  |
   |<-- SSE tool_call ------|                         |-- exec tool -------> |----------------->|
   |                        |                         | <-- result --------- | <----------------|
   |<-- SSE tool_result ----|<-- SSE tool_result ---- |                      |                  |
   |                        |                         |-- continue Chat ---> |                  |
   |                        | ... repeat until end                           |                  |
   |<-- SSE end ------------|                         |                      |                  |
```

### Streaming protocol

Server-Sent Events on `POST /api/chat/threads/:id/messages` (request body has user text; response is `text/event-stream`). Event names mirror `llm.EventType`: `text_delta`, `tool_call`, `tool_result`, `end`, `error`. This keeps the existing WebSocket collab layer (Yjs) untouched.

## Database schema

```sql
CREATE TABLE threads (
    id TEXT PRIMARY KEY,              -- uuid
    user_id TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT 'New chat',
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);
CREATE INDEX idx_threads_user ON threads(user_id, updated_at DESC);

CREATE TABLE messages (
    id TEXT PRIMARY KEY,              -- uuid
    thread_id TEXT NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
    role TEXT NOT NULL,               -- 'user' | 'assistant' | 'tool'
    content TEXT NOT NULL,            -- text for user/assistant; JSON for tool
    tool_calls TEXT,                  -- JSON array of {id,name,args}, nullable
    tool_call_id TEXT,                -- FK into prior assistant's tool_calls, for role='tool'
    created_at INTEGER NOT NULL
);
CREATE INDEX idx_messages_thread ON messages(thread_id, created_at);

CREATE TABLE user_llm_settings (
    user_id TEXT PRIMARY KEY,
    provider TEXT NOT NULL,           -- 'openai' | 'anthropic' | 'ollama' | 'lmstudio'
    model TEXT NOT NULL,
    api_key_encrypted BLOB,           -- nullable for ollama/lmstudio
    base_url TEXT,                    -- nullable; overrides default (used for ollama/lmstudio)
    updated_at INTEGER NOT NULL
);
```

## HTTP API

| Method | Path                                          | Purpose                                                |
|--------|-----------------------------------------------|--------------------------------------------------------|
| GET    | `/api/chat/threads`                           | List user's threads                                    |
| POST   | `/api/chat/threads`                           | Create thread (returns `{id, title}`)                  |
| PATCH  | `/api/chat/threads/:id`                       | Rename thread                                          |
| DELETE | `/api/chat/threads/:id`                       | Delete thread                                          |
| GET    | `/api/chat/threads/:id/messages`              | List messages                                          |
| POST   | `/api/chat/threads/:id/messages`              | Send user message; response is SSE stream              |
| GET    | `/api/settings/llm`                           | Current settings (API key returned as `****` mask)     |
| PUT    | `/api/settings/llm`                           | Update provider/model/api_key/base_url                 |

All endpoints require auth via the existing `auth.Middleware` (JWT).

## Frontend (React)

New folder `web/src/components/ChatSidebar/`:

- `ChatSidebar.tsx` — root, collapsible right-side panel toggled from the top bar.
- `ThreadList.tsx` — list/create/rename/delete threads.
- `ChatView.tsx` — renders messages, subscribes to SSE on send, appends events. Tool calls rendered as collapsible cards showing name + args + result. Writes show a before/after diff card.
- `Settings.tsx` — provider dropdown, model input, API-key field (write-only), base_url field for local providers.
- `api.ts` — wraps fetch+EventSource calls.

SSE parsing: use native `EventSource` for GET streams is not applicable (we POST), so use `fetch` with a `ReadableStream` reader and parse the `data: {...}\n\n` frames manually (helper in `api.ts`).

App integration: `App.tsx` gains a right-side panel next to the editor. Panel state (open/closed width) persisted in `localStorage`.

## Error handling

- **Provider errors** (network, 4xx/5xx): surface as `error` event in SSE stream; UI shows inline error card with retry button. Partial assistant message is saved to SQLite.
- **Tool errors** (file not found, forbidden path, ETag mismatch): converted into a tool_result with `is_error: true`; agent loop continues so the model can recover or apologize. User sees the error in the tool-call card.
- **API key missing / invalid settings**: 400 from `POST /messages` with clear message; UI links to Settings.
- **Context-length overflow**: detect provider-specific errors, surface `error` event asking the user to start a new thread. No auto-summarization in v1.
- **Concurrent writes**: `write_file` tool accepts optional `if_match` ETag; the tool description instructs the model to read first when editing. ETag mismatch surfaces as tool error.

## Testing

- `internal/llm/*` unit tests with a mock HTTP transport per provider, asserting request shape and event normalization.
- `internal/agent/loop_test.go` with a fake `Provider` that emits scripted events, driving a full tool-call round-trip against an in-memory store.
- `internal/agent/threads_test.go` against a temp SQLite DB.
- `internal/api/chat_test.go` end-to-end via `httptest`, using the fake provider, verifying SSE frames.
- Frontend: Vitest for the SSE parser helper; component smoke tests for `ChatView` rendering scripted event sequences.

## Security notes

- API keys encrypted at rest with AES-GCM keyed off `JWT_SECRET` (HKDF-expanded).
- All tool calls scoped to the authenticated user's vault + `shared/` tree via existing `mcp.ScopedStore`.
- SSE endpoints require JWT auth same as REST endpoints.
- Provider base URLs validated against `http(s)://` schemes to prevent SSRF into `file://` etc.

## Non-goals / future

- Cost/usage reporting, rate-limit backoff, multi-model routing, streamed audio, @-mentions that auto-attach files as context, inline @file completion in the chat input. All of these are deliberately out of v1.
