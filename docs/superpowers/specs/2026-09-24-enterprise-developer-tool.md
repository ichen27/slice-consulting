# Enterprise Knowledge Base System: developer release

## Intent and authority
Ivan authorized an autonomous developer-tool release, renaming Slice Consulting, compact commits, strong comments/documentation, and real demos/media. Focus on a usable local knowledge workspace with CLI/MCP integration and reproducible evaluation. The requested 85% average is a target, not a result. Approval pauses are waived by his explicit instruction to finish autonomously.

## Design
Retain Go, SQLite, Markdown, React, and the existing collaboration/chat architecture. Preserve original dirty checkout. Use committed HEAD as the release baseline. Upgrade substring search to deterministic BM25 document retrieval shared by the application and benchmark runner. Keep APIs compatible. Expose benchmark inputs separately from expected answers and evidence labels. Publish per-dataset counts, hashes, metrics, predictions and limitations; never average unlike metrics or present retrieval as answer correctness.

Make the workspace independently runnable with synthetic example documents and a loopback-only demo. No production data or credentials enter screenshots. Present the public name Enterprise Knowledge Base System, shortened to EKB in navigation; keep legacy configuration aliases for compatibility. Verify CLI, MCP, search, UI, and build paths. Document provider-dependent chat separately from the no-key local demonstration.

## Alternatives considered
A documentation-only refresh would conceal missing functionality. A complete rewrite would discard working collaboration and provider support. A focused release on the existing architecture gives the shortest reproducible path while preserving history.

## Acceptance
- Ranked search handles natural language token overlap, deterministic ties, no-match queries, Unicode and path boundaries.
- Benchmarks have reproducible data preparation and model-free retrieval runs using the exact production ranker; official QA remains a separately described metric unless actually run.
- Developer setup, actual demo screenshots, architecture/tradeoffs, contribution guide and CI work from a clean checkout.
- Existing local pending changes stay untouched. Meaningful commits represent work actually performed; no history rewriting.
