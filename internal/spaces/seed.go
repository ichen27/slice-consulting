package spaces

import (
	"os"
	"path/filepath"
)

// SeedFile is a single note or index file to write under a space.
type SeedFile struct {
	RelPath string // relative to the space root, e.g. "notes/foo.md" or "_index/clients.md"
	Content string
}

// WriteSeedIfEmpty writes each file under data/<Root(spaceID)>/<RelPath>
// but only if the target file does not already exist. Safe to call on every
// startup — will not overwrite edits.
func WriteSeedIfEmpty(dataDir, spaceID string, files []SeedFile) error {
	if err := EnsureDirs(dataDir, spaceID); err != nil {
		return err
	}
	for _, f := range files {
		full := filepath.Join(dataDir, Root(spaceID), f.RelPath)
		if _, err := os.Stat(full); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(f.Content), 0644); err != nil {
			return err
		}
	}
	return nil
}

// SliceConsultingSeed returns a realistic content bundle for the demo
// "Slice Consulting" team space: a handful of notes across clients,
// consultants, meetings, and logs, plus pre-computed index files so the
// dashboard is populated even without a live LLM rebuild.
func SliceConsultingSeed() []SeedFile {
	return []SeedFile{
		{RelPath: "notes/clients/acme/kickoff.md", Content: acmeKickoff},
		{RelPath: "notes/clients/acme/weekly-review.md", Content: acmeReview},
		{RelPath: "notes/clients/globex/scope.md", Content: globexScope},
		{RelPath: "notes/consultants/ivan.md", Content: consultantIvan},
		{RelPath: "notes/consultants/sarah.md", Content: consultantSarah},
		{RelPath: "notes/meetings/2026-04-22-acme-sync.md", Content: acmeSync},
		{RelPath: "notes/logs/2026-04-15-acme.md", Content: log415},
		{RelPath: "notes/logs/2026-04-18-globex.md", Content: log418},

		{RelPath: "_index/clients.md", Content: seedClientsIndex},
		{RelPath: "_index/consultants.md", Content: seedConsultantsIndex},
		{RelPath: "_index/calendar.md", Content: seedCalendarIndex},
		{RelPath: "_index/work-logs.md", Content: seedWorkLogsIndex},
	}
}

const acmeKickoff = `# Acme Corp — Kickoff

Met with the Acme leadership team on 2026-03-14 to kick off the Q2 rebrand and site relaunch. Key stakeholders: Jane Liu (CMO), Dev Patel (Head of Engineering).

Scope: brand refresh, design system, marketing site rebuild on Next.js. Target launch mid-June.

Consultants assigned: [[Ivan Chen]], [[Sarah Johnson]].
`

const acmeReview = `# Acme — Weekly Review 2026-04-08

Design system v0.3 in review. Homepage hero reshot on Monday. Engineering has started the migration from the old WordPress stack.

Risks: asset pipeline for images is slow — may need a CDN swap before launch.
`

const globexScope = `# Globex — Security Audit Scope

Globex engaged us for a security audit in March but paused the engagement pending their SOC2 Type II report from their provider. Expected to resume mid-May.

Primary contact: Morgan Cho.
Consultants held: [[Sarah Johnson]].
`

const consultantIvan = `# Ivan Chen

Founder / Principal consultant. Focus: product strategy, design systems.
Contact: ivan@slice.co.
`

const consultantSarah = `# Sarah Johnson

Senior consultant. Focus: security, infra, compliance.
Contact: sarah@slice.co.
`

const acmeSync = `# Acme Weekly Sync — 2026-04-22

Weekly sync with Acme. 30 minutes, 10am. Attendees: Ivan, Jane Liu, Dev Patel.

Agenda:
- Design system v0.4 review
- Launch runbook
- Open risks
`

const log415 = `# Work log — 2026-04-15

Ivan, Acme, 4.5 hours. Design system component audit + handoff prep.
`

const log418 = `# Work log — 2026-04-18

Sarah, Globex, 2 hours. Reviewed SOC2 gap analysis, prepped resumption plan.
`

const seedClientsIndex = `# Clients

## Acme Corp
- **Status:** Active
- **Engagement:** Q2 Rebrand & Site Relaunch
- **Consultants:** [[Ivan Chen]], [[Sarah Johnson]]
- **Source notes:** [[clients/acme/kickoff]], [[clients/acme/weekly-review]]

Brand refresh + marketing site on Next.js. Target launch mid-June.

## Globex
- **Status:** Paused
- **Engagement:** Security audit
- **Consultants:** [[Sarah Johnson]]
- **Source notes:** [[clients/globex/scope]]

On hold pending SOC2 Type II report. Expected to resume mid-May.
`

const seedConsultantsIndex = `# Consultants

## Ivan Chen
- **Role:** Founder / Principal
- **Email:** ivan@slice.co
- **Active Engagements:** [[Acme Corp]]
- **Source notes:** [[consultants/ivan]]

## Sarah Johnson
- **Role:** Senior Consultant
- **Email:** sarah@slice.co
- **Active Engagements:** [[Acme Corp]], [[Globex]]
- **Source notes:** [[consultants/sarah]]
`

const seedCalendarIndex = `# Calendar

## Acme Weekly Sync
- **When:** 2026-04-22T10:00:00Z
- **Duration:** 30m
- **Attendees:** [[Ivan Chen]]
- **Client:** [[Acme Corp]]
- **Source notes:** [[meetings/2026-04-22-acme-sync]]
`

const seedWorkLogsIndex = `# Work Logs

## Ivan / Acme / 2026-04-15
- **Date:** 2026-04-15
- **Consultant:** [[Ivan Chen]]
- **Client:** [[Acme Corp]]
- **Hours:** 4.5
- **Source notes:** [[logs/2026-04-15-acme]]

## Sarah / Globex / 2026-04-18
- **Date:** 2026-04-18
- **Consultant:** [[Sarah Johnson]]
- **Client:** [[Globex]]
- **Hours:** 2.0
- **Source notes:** [[logs/2026-04-18-globex]]
`
