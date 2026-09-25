# Run EKB locally

## Prerequisites

- Go matching `go.mod` (Go 1.26.1 or later compatible toolchain)
- Node.js 22 and npm
- Python 3 for demo seeding
- A C compiler for the SQLite driver (Xcode Command Line Tools on macOS; GCC on Linux)

## One-command synthetic demo

From the repository root:

```sh
make demo
```

Open [127.0.0.1:8096](http://127.0.0.1:8096) and choose **Local demo login**. Search `deployment rollback`, open a result, and inspect its original Markdown source. Open **Engineering** to edit a note or create a category.

The runner installs frontend packages if needed, builds both applications, starts the Go server on loopback, and seeds eight fictional engineering documents. No OAuth or model key is required. It stores the database, files, executable, and server log under `.demo/`; it never uses a configured production data directory. Existing demo documents are preserved. Stop with Ctrl-C. An occupied port fails clearly; use `DEMO_PORT=8097 make demo` for another port.

The demo enables a development identity. The login bypass is for local evaluation only. Normal deployments should omit `DEV_MODE` and configure OAuth and their own JWT secret. The sign-in screen only displays methods reported by `/api/auth/providers`. Google and GitHub callback routes are implemented and tested with local mocks; live external provider credentials were not exercised for this demo.

## Development with live reload

In one terminal, from the repository root:

```sh
DEV_MODE=1 go run ./cmd/server
```

In another:

```sh
cd web
npm ci
npm run dev
```

The API defaults to `127.0.0.1:8080`; Vite defaults to `localhost:5173` and proxies `/api` and `/ws` to the API. Visit the Vite URL and use its login link so the callback remains on that origin. The built demo serves UI and API from one origin.

## Verify changes

```sh
make check
# Stronger backend checks:
go test -race ./...
go vet ./...
```

CI runs Go race tests, vet, builds, frontend tests, and the production frontend build. The React overview test exercises search and source inspection; the Markdown tests check editing round trips.

## Useful entry points

| Location | Purpose |
| --- | --- |
| `cmd/server/main.go` | HTTP service, development identity, MCP mode |
| `internal/search/` | Retrieval implementation and tests |
| `internal/access/` | Accessible-root checks |
| `internal/store/` | Markdown file operations and entity tags |
| `web/src/dashboard/DashboardHome.tsx` | Workspace overview, search, source viewer |
| `web/src/editor/` | Rich text editing and collaboration transport |
| `examples/knowledge/` | Public synthetic demo corpus |
| `scripts/demo.sh` | Isolated local demo lifecycle |

See [architecture](architecture.md), [MCP integration](mcp.md), [benchmark methodology](benchmarks.md), and [demo walkthrough](demo.md).
