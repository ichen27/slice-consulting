# Incident response checklist

Synthetic example · Owner: Platform engineering

## First response

Identify the affected workflow, assign an incident lead, and write a short status update. Record observations separately from hypotheses. Keep timestamps in UTC.

## Triage

Check recent deployments, upstream dependencies, queue growth, and database health. If the incident follows a release, consult [[deployment-rollback]] before choosing a mitigation.

## Communication

Keep a running incident log with impact, mitigation, owner, and next update. Never place credentials or customer data in an incident note.

## Resolution

Validate recovery from the affected user workflow, then document the cause and follow-up work. A healthy process alone does not prove that the service has recovered.
