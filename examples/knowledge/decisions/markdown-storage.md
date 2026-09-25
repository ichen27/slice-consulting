# ADR 001: Keep knowledge in Markdown

Status: Accepted for this sample architecture

## Context

Engineering notes need to remain readable across tools and model providers. A proprietary document format would couple the knowledge layer to a single client.

## Decision

Store note content as UTF-8 Markdown files. Keep identities, memberships, and settings in SQLite. Use HTTP entity tags to detect conflicting edits.

## Consequences

Developers can inspect and export source files directly. Rich text is an editing view over Markdown. File writes need path validation and concurrency controls. This decision does not promise lossless support for every Markdown dialect.

Related: [[../architecture/system-overview]] and [[../reference/concurrent-editing]].
