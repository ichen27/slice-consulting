# Slice Consulting

Slice is a local-first knowledge workspace for writing, organizing, searching, and exploring connected notes. It combines a Go backend, a React frontend, collaborative editing, a graph view, OAuth login, and an MCP interface for AI agent workflows.

## Features

### 1. Structured workspace and file tree
- Browse a personal vault under `users/<id>` and a shared workspace under `shared/`.
- Create, rename, and delete categories and files from the sidebar.
- Open files directly into the editor.

### 2. Rich Markdown editing
- Edit Markdown documents in a TipTap-powered editor.
- Save manually or rely on the built-in autosave loop.
- Preserve file concurrency with ETag-based writes.

### 3. Real-time collaboration
- Collaborative editing is powered by Yjs over WebSockets.
- Active sessions track locks/status for open files.
- Collaboration cursors show other active editors in the same document.

### 4. Search
- Full-text search across Markdown content from the sidebar.
- Matching files surface with path, line, score, and snippet context.
- CLI access is also available through `slice-cli search`.

### 5. Knowledge graph
- Build and query a graph of workspace relationships.
- Visualize documents and relationships in an interactive D3 graph.
- Switch between the editor and graph from the main app UI.

### 6. Authentication
- Sign in with Google OAuth or GitHub OAuth.
- A `DEV_MODE=1` bypass is available for local development through `/api/auth/dev-login`.

### 7. AI / MCP integration
- The server can run in `mcp` mode over stdio.
- MCP adapters expose file and search operations for agent workflows.

### 8. CLI
- `slice-cli` supports listing files, reading files, writing files, checking lock status, uploading binaries, and searching content.

## How The Main Flows Work

### Web app flow
1. Start the Go API server and the Vite frontend.
2. Sign in with Google, GitHub, or the local dev login.
3. Select a file from the sidebar or create a new category/file.
4. Edit content in the Markdown editor.
5. Search from the sidebar or open the graph view to inspect relationships.

### Collaboration flow
1. Opening a file creates a collaboration session tied to its path.
2. Yjs syncs document state through the WebSocket relay.
3. The editor autosaves Markdown back to the server after changes settle.
4. File status endpoints expose lock/client state for the CLI or UI.

### Graph flow
1. Graph data is built from workspace content with `scripts/build_graph.py`.
2. The backend serves graph JSON from `/api/graph`.
3. The React app renders the graph with D3 and lets users click nodes to open files.

### MCP flow
1. Run the server with `mcp` as the first argument.
2. Provide `SLICE_API_KEY`.
3. The process serves JSON-RPC over stdio for agent integrations.

## Tech Stack

### Backend
- Go
- Chi router
- SQLite
- Custom filesystem-backed content store
- WebSockets for collaboration
- OAuth2 for Google and GitHub login

### Frontend
- React 18
- TypeScript
- Vite
- TipTap editor
- Yjs and `y-websocket`
- D3 for graph visualization

### Tooling and tests
- Go test
- Vitest
- Make
- Python script for graph generation

## Project Layout

```text
cmd/server        HTTP server and MCP entrypoint
cmd/slice-cli     Command-line client
internal/api      File, search, and graph HTTP handlers
internal/auth     JWT, middleware, and OAuth logic
internal/db       SQLite access
internal/graph    Graph builder
internal/mcp      MCP server and adapters
internal/search   Full-text search
internal/store    Filesystem and session tracking
internal/ws       Collaboration relay
scripts/          Graph build helper(s)
web/              React frontend
test/             Smoke tests
```

## Local Development

### Prerequisites
- Go
- Node.js + npm
- Python 3

### Environment

Set the values you need before starting the server:

```bash
export PORT=8080
export DATA_DIR=./data
export DB_PATH=./slice.db
export JWT_SECRET='change-me-in-production-at-least-32!'
export DEV_MODE=1
```

OAuth is optional for local development. If you want real provider login, also set:

```bash
export GOOGLE_CLIENT_ID=...
export GOOGLE_CLIENT_SECRET=...
export GITHUB_CLIENT_ID=...
export GITHUB_CLIENT_SECRET=...
export BASE_URL=http://localhost:8080
```

### Run locally

Backend:

```bash
make dev
```

Frontend:

```bash
make dev-web
```

Or both:

```bash
make dev-all
```

The frontend runs on `http://localhost:5173` and the API runs on `http://localhost:8080`.

### Build

```bash
make build
make build-cli
make build-web
```

### Test

```bash
make test
cd web && npm test
```

## CLI Usage

```bash
export SLICE_URL=http://localhost:8080
export SLICE_API_KEY=your-api-key

./bin/slice-cli ls
./bin/slice-cli search "knowledge graph"
./bin/slice-cli read shared/example.md
./bin/slice-cli write shared/example.md ./local.md
```

## Notes

- This repository currently uses local filesystem storage for documents plus SQLite for app/auth state.
- `slice.db`, `data/`, and local build artifacts are intentionally ignored and not committed.
