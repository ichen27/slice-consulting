# Architecture

EKB separates durable source content from the clients that retrieve and edit it. Markdown files hold knowledge; SQLite holds identities, memberships, tokens, and application metadata. The React interface and MCP clients use the same Go storage and retrieval packages.

```mermaid
flowchart LR
    Browser[React workspace] -->|HTTP + JWT| API[Go HTTP API]
    Browser <-->|Authenticated WebSocket| Relay[Collaboration relay]
    Agent[MCP client] -->|stdio + API token| MCP[Go MCP adapter]
    API --> Access[Accessible roots]
    MCP --> Access
    Access --> Search[Ranked search]
    Access --> Store[File store]
    Search --> Markdown[(Markdown documents)]
    Store --> Markdown
    API --> SQLite[(SQLite metadata)]
    MCP --> SQLite
```

## Request and storage boundaries

1. The HTTP service authenticates a JWT or supported API token before routing application requests.
2. Accessible roots include the identity's private directory, the global shared tree, and team spaces where the identity is a member.
3. File operations validate paths. Updates carry an ETag to detect conflicting writes. The store rejects symbolic links in data paths.
4. Search returns a source path, matching snippet, line reference, and ranking score. The frontend renders actual results from the API.
5. Browser collaboration sends a token on a same-origin WebSocket connection. It is separate from the persisted Markdown save operation.

MCP authenticates when its stdio process starts and captures the permitted space roots at that time. Restart it after membership or token changes. Global `shared/` is accessible to authenticated identities; it is not a team-private folder.

## Source layout

```text
DATA_DIR/
  spaces/<space-id>/notes/       # team or personal space documents
  spaces/<space-id>/_index/      # optional generated dashboard summaries
  users/<user-id>/               # legacy private document layout
  shared/                       # legacy globally shared document layout
```

`DB_PATH` should point to the same SQLite database for HTTP and MCP processes. Use absolute paths in external client configurations; their working directory may differ from the repository root.

## Retrieval and evaluation

The search implementation lives in `internal/search/`. Ranking quality and timing are evaluated by the reproducible harness described in [benchmarks](benchmarks.md). Ranking scores are ordering signals for a query, not calibrated probabilities or confidence in an answer.

## Optional capabilities

The repository also contains a built-in graph view and a command-line client. Provider-backed chat, dashboard index rebuilding, and some upload/conversion paths require additional credentials or external tools. The default demo demonstrates source editing and retrieval without those dependencies; it does not claim every optional integration is configured.

## Trade-offs

Local Markdown and SQLite make the system straightforward to inspect and run. They do not provide distributed storage, high availability, a hosted identity service, or a durable external search cluster. Browser editing converts between Markdown and an editor document model; supported round trips are covered by frontend tests. Evaluate richer Markdown extensions before importing a large existing vault.
