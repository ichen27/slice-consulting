# Slice Dashboard — Design

**Date:** 2026-04-21
**Status:** Approved for implementation

## 1. Summary

Add a CRM-style landing dashboard above the existing folder/editor UI. Users get a personal space plus any number of shared spaces; each space surfaces four structured views — Clients, Consultants, Calendar, Work Logs — powered by Markdown "index" files that are regenerated on demand by an LLM from the space's notes.

## 2. Goals

- A dashboard landing view with an at-a-glance overview of every space the user belongs to.
- First-class multi-space model (personal + shared).
- Source of truth is Markdown, not SQL: each space owns four index files (`_index/clients.md`, `_index/consultants.md`, `_index/calendar.md`, `_index/work-logs.md`). The LLM rewrites them; a deterministic Go parser produces JSON for the UI.
- Manual rebuild button + debounced auto-rebuild on note save.
- The current folder/editor view remains available as a "deep view" per space.

## 3. Non-goals (YAGNI)

- External calendar sync.
- Multi-tenant billing or RBAC beyond `owner`/`member`.
- Custom entity kinds per space.
- Real-time collab on `_index/*.md` (pipeline-written only).
- Hierarchical/map-reduce rebuild — spec'd but gated behind a token threshold; implement only if it bites.

## 4. Architecture

```
Notes (Markdown)  ──(save)──►  Rebuild queue  ──(LLM)──►  _index/*.md
                                                              │
                                                              ▼
                                                    indexmd parser (deterministic)
                                                              │
                                                              ▼
                                                    /api/spaces/:id/index/*
                                                              │
                                                              ▼
                                                    React Dashboard widgets
```

Four building blocks:

1. **Space model** — DB tables, storage layout, auth.
2. **Index-MD pipeline** — LLM rebuild job + deterministic parser.
3. **Dashboard API** — HTTP handlers.
4. **Dashboard UI** — React routes and components.

## 5. Space model

> Terminology: this design uses **space** throughout because the repo already has a partial `spaces` / `space_members` scaffold (`internal/api/spaces.go`, `internal/db/db.go`). We extend it rather than introduce a parallel "space" primitive.

### DB schema (extends existing)

Existing (unchanged):

```sql
CREATE TABLE spaces (
    id         TEXT PRIMARY KEY,
    slug       TEXT UNIQUE NOT NULL,
    name       TEXT NOT NULL,
    created_by TEXT NOT NULL REFERENCES users(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE space_members (
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    user_id  TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role     TEXT NOT NULL CHECK(role IN ('owner', 'editor', 'viewer')),
    PRIMARY KEY (space_id, user_id)
);
```

Additive changes:

```sql
ALTER TABLE spaces ADD COLUMN kind TEXT NOT NULL DEFAULT 'shared'
    CHECK (kind IN ('personal','shared'));
CREATE INDEX IF NOT EXISTS idx_space_members_user ON space_members(user_id);
```

Role semantics: existing `owner/editor/viewer` is kept. Personal spaces always have exactly one member with role `owner`.

### Storage layout

```
data/
  spaces/
    <space_id>/
      notes/              # Markdown notes (replaces today's users/<id>, shared/)
      _index/
        clients.md
        consultants.md
        calendar.md
        work-logs.md
      .dashboard.json     # per-space settings (auto_rebuild, last_rebuild_*, token usage)
```

### Migration

On first boot after feature ships:

1. For each existing user, create a personal space `personal-<user_id>`, owner = that user, and move `data/users/<user_id>/*` into `data/spaces/personal-<user_id>/notes/`.
2. Create a shared space `shared-default` with every existing user as a `member` (one arbitrary user as `owner`), and move `data/shared/*` into `data/spaces/shared-default/notes/`.
3. Leave a compatibility shim in `internal/store` that resolves legacy paths (`users/<id>/...`, `shared/...`) to the new space paths for one release cycle.
4. Initialize empty `_index/*.md` files for every space.

### Auth

JWT middleware already authenticates users. Every file/search/graph/dashboard route that includes `:spaceId` must call a `requireMember(spaceID, userID)` check. Personal spaces have exactly one member (the owner) and cannot be deleted.

## 6. Index MD format

Human-editable, LLM-friendly, strict enough to parse deterministically. Same grammar across all four files: `# <Title>`, then level-2 heading per entity, fixed set of bold-labelled bullet fields, optional free-form paragraph summary.

### `_index/clients.md`

```markdown
# Clients

## Acme Corp
- **Status:** Active
- **Engagement:** Redesign Q2
- **Consultants:** [[Alice Chen]], [[Bob Patel]]
- **Source notes:** [[clients/acme/kickoff]], [[clients/acme/review-apr]]

Rebranding + site relaunch. Kickoff 2026-03-14, review weekly.
```

Required fields: `Status`, `Engagement`, `Consultants`, `Source notes`. Summary paragraph optional.

### `_index/consultants.md`

Required fields: `Role`, `Email`, `Active Engagements`, `Source notes`.

### `_index/calendar.md`

Required fields: `When` (ISO 8601), `Duration`, `Attendees`, `Client`, `Source notes`.

### `_index/work-logs.md`

Required fields: `Date` (YYYY-MM-DD), `Consultant`, `Client`, `Hours`, `Source notes`.

Unknown fields are tolerated (forward-compat). Missing required fields emit a row-level warning but do not abort the parse.

## 7. Rebuild pipeline

- **Trigger:** manual "Rebuild dashboard" button + on-save debounce (30s idle per space). Debounce configurable per-space via `.dashboard.json`, default on.
- **Queue:** in-process per-space mutex in a new `internal/dashboard` package. At most one rebuild in flight per space; extra triggers collapse into a single next-run.
- **Scope:** full rebuild of all four index files per run. One LLM call, inputs = every note in the space, outputs = four MD files written atomically (temp-file + rename per file).
- **Model:** `claude-sonnet-4-6` by default, configurable via `DASHBOARD_MODEL` env var. Static instructions + schema examples in a cached system prompt; only the notes corpus varies.
- **Cost guardrail:** spaces over `DASHBOARD_TOKEN_LIMIT` (default 150k input tokens) fall back to hierarchical rebuild — per-note extract to JSON, then one assemble-the-index call per file kind. **Spec'd but not implemented until needed.**
- **Observability:** `.dashboard.json` tracks `last_rebuild_at`, `last_rebuild_status` (`ok`|`partial`|`error`), `last_rebuild_error`, `token_usage`. Surfaced in the dashboard header.

## 8. Deterministic parser

New Go package `internal/indexmd`:

```go
type Kind string
const (
    KindClients     Kind = "clients"
    KindConsultants Kind = "consultants"
    KindCalendar    Kind = "calendar"
    KindWorkLogs    Kind = "work-logs"
)

type ParseResult struct {
    Entities []Entity   // typed per kind
    Warnings []Warning  // row-level, non-fatal
}

func Parse(kind Kind, markdown string) (ParseResult, error)
```

Entities are typed structs: `Client`, `Consultant`, `CalendarEvent`, `WorkLogEntry`. Wikilinks in `Source notes` become `[]string` note paths. Unit-tested with golden MD files; no LLM in tests.

## 9. Dashboard HTTP API

New handlers in `internal/api/dashboard.go`:

| Method | Path | Description |
|-------|------|-------------|
| GET  | `/api/spaces`                            | List spaces the caller belongs to |
| POST | `/api/spaces`                            | Create a shared space (personal is auto) |
| GET  | `/api/spaces/:id`                        | Metadata + rebuild status |
| GET  | `/api/spaces/:id/index/:kind`            | Parsed JSON for one entity kind |
| POST | `/api/spaces/:id/rebuild`                | Enqueue a rebuild |
| GET  | `/api/spaces/:id/stats`                  | Note count, last activity, totals |

Existing file/search/graph routes move under `/api/spaces/:id/…`. Old paths 307-redirect for one release.

## 10. Frontend

### Routing (new dep: `react-router-dom`)

| Path | Component |
|------|-----------|
| `/`                              | `DashboardHome` — space cards + global "New Note" + recent activity |
| `/w/:spaceId`                       | `SpaceDashboard` — analytics strip + 4 widget cards + rebuild status |
| `/w/:spaceId/:kind`                 | `IndexView` — full table for one entity kind |
| `/w/:spaceId/notes`                 | Existing `Sidebar` + `Editor` (deep view), bound to space |
| `/w/:spaceId/notes/*path`           | Same, with a file selected |

### New components (`web/src/dashboard/`)

`DashboardHome.tsx`, `SpaceDashboard.tsx`, `SpaceSwitcher.tsx`, `WidgetCard.tsx`, `ClientsWidget.tsx`, `ConsultantsWidget.tsx`, `CalendarWidget.tsx` (minimal month grid, no new heavy dep), `WorkLogsWidget.tsx`, `IndexView.tsx`, `RebuildButton.tsx`, `NewNoteDialog.tsx`.

Widgets show a "stale" badge when `last_rebuild_at` is older than the space's most recent note save.

### Preserving existing UI

`App.tsx` becomes a route shell. Today's sidebar + editor are reused verbatim under `/w/:spaceId/notes`, so no regressions on the deep-editing flow.

## 11. Error handling & edge cases

- **Malformed MD from LLM:** parser reports per-row warnings; raw MD still available in a "Source" tab on the widget; status = `partial`.
- **Concurrent save during rebuild:** debounce resets; next rebuild sees latest state. Worst case: one extra rebuild cycle.
- **Empty space:** index files written as empty headings; widgets show empty states, not errors.
- **User removed from space:** membership row deleted; personal space untouched.
- **Personal space deletion:** disallowed at API layer.
- **Note deletion:** dangling wikilinks in `Source notes` cleared by the next full rebuild — no sweeper needed.

## 12. Testing

- Go unit: `indexmd` parser (golden files), space migration round-trip, dashboard handlers, member-auth middleware.
- Go integration: rebuild pipeline with a mocked LLM client returning deterministic fixture MD.
- Vitest: widget components render from fixture JSON; stale-badge logic; space switcher.
- Manual smoke: create space → add 3 notes mentioning a client → click rebuild → see client appear → edit note → re-rebuild → see update → invite user → verify shared space shows up for them.

## 13. Rollout order (within this spec)

1. Space data model + migration + compat shim (no UI change).
2. `indexmd` parser + golden tests.
3. Rebuild pipeline + `/rebuild` endpoint (manual only, no UI).
4. Dashboard API.
5. Dashboard UI — home, space dashboard, widgets, index views.
6. Auto-rebuild debounce.
7. Remove compat shim.

Each step is a separate commit / review cycle.
