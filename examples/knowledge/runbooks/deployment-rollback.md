# Deployment rollback runbook

Synthetic example · Service: Atlas API · Owner: Platform engineering

## When to roll back

Roll back the deployment when the release introduces sustained API errors or breaks a critical customer workflow. Confirm the current release identifier before taking action.

## Rollback procedure

1. Pause new deployments and announce incident ownership.
2. Compare the new release error rate with the last known good version.
3. Restore the previous immutable application image.
4. Verify the health endpoint, a representative read, and a representative write.
5. Record the incident, release identifier, and verification results.

## Database caution

An application rollback does not reverse a database migration. Confirm schema compatibility before changing the application version. Prefer additive migrations that remain compatible with the previous release.

## Follow-up

Capture the trigger and the missing validation in a short incident review. Link the review from the release decision. See [[../decisions/backward-compatible-migrations]].
