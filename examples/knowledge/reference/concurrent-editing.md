# Concurrent editing and entity tags

Synthetic reference · Storage behavior

## Avoid lost updates

A file read returns an ETag representing the current content. Send that tag as If-Match when writing a replacement. If another writer has changed the document, the stale write must fail rather than silently overwrite newer work.

## Human editing

The browser provides a rich text view of Markdown. Active editing sessions can report that a document is busy. An agent should inspect the status and retry after the human finishes instead of forcing a write.

## Example workflow

Read document → retain ETag → propose update → submit with If-Match → inspect response.

On conflict, read the latest document again and reconcile the change. See [[../decisions/markdown-storage]].
