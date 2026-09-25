# ADR 002: Use backward-compatible database migrations

Status: Accepted for this sample architecture

## Context

Rolling releases can run two application versions at once. A destructive database migration can prevent a safe deployment rollback.

## Decision

Use an expand-and-contract sequence: add the new schema, deploy code that supports both forms, backfill data, then remove the old schema in a later release.

## Validation

Test the previous application version against the expanded schema. Document a recovery procedure and the boundary after which rollback requires data repair.

## Trade-off

Compatibility increases temporary complexity but keeps the deployment rollback path available. See [[../runbooks/deployment-rollback]].
