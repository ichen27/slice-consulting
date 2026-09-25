# Enterprise developer tool implementation plan

> For agentic workers: use the executing-plans workflow within owned files. Parent owns retrieval/evaluation/backend; experience worker owns web/demo/docs/CI. Test behavior changes before implementation.

**Goal:** Deliver a reproducible local knowledge developer tool and honest benchmark evidence.
**Architecture:** Go retrieval shared by HTTP, CLI, MCP and a JSONL benchmark runner; existing SQLite/Markdown workspace and React UI.
**Tech Stack:** Go 1.26.1, React/TypeScript/Vite, Python standard library evaluation preparation.
**Spec:** ../specs/2026-09-24-enterprise-developer-tool.md

## Global constraints
Use SSD worktree; preserve active checkout. No fabricated scores, customer data, or rewrites of prior commits. No regression from existing test baseline.

## Review focus
Traversal/symlink escapes; cross-user access; queries without matching terms; malformed or empty benchmark records; first-run setup without credentials. Add regression coverage in owning modules.

## Tasks
- [x] Retrieval: add behavior tests to internal/search; implement shared immutable BM25 index and filesystem adapter, stable ties and scope confinement. Validate go test ./... and commit.
- [x] Evaluation: add cmd/ekb-bench JSONL interface and Python adapters/tests for official datasets. Keep labels outside documents, report per-question results plus provenance. Run real datasets and commit runner and measured evidence separately.
- [x] Developer experience: rebrand web, seed example workspace, implement scripts/demo and documented Make targets, capture browser-verified media, add CI and contributor/architecture docs. Run frontend suite/build and demo walkthrough. Worker owns this task.
- [x] Integration: reconcile workspace scope access and MCP/CLI compatibility; test realistic denied paths and first-run configuration. Update README and benchmark guide to exactly verified behavior.
- [ ] Review and publish: inspect diff, complete independent review, run full checks, push compact commits and rename repository if safe. Verify remote branch/CI/media and save final context in Obsidian.

## Baseline
Go full suite passed on 2026-09-24 at 6fdf103. The source main is 19 commits ahead of origin/main. Pending user edits exist only in original checkout and are excluded from release.

## Verification and review
Go suite, race detector and vet pass; frontend suite/build and real browser demo verified. Independent backend review found root-listing, graph scope and workspace-slug defects, now covered by passing regressions. OAuth callback review found no remaining important issues; live provider credentials were not used. Benchmark request reconstruction audited all 2,370 evaluated queries. Frozen macro all-evidence session recall@5 is 85.47%; not official QA or a full ConvoMem result.
