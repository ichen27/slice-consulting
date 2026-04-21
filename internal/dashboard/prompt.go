package dashboard

import (
	"fmt"
	"regexp"
	"strings"
)

const systemPrompt = `You are the indexing engine for a knowledge-base app called Slice. You receive the full set of Markdown notes from a single "space" (workspace) and must produce FOUR Markdown index files that summarise the structured information in those notes. The files are:

1. clients.md — companies/clients the team is consulting for
2. consultants.md — people doing the consulting work
3. calendar.md — meetings, events, deadlines
4. work-logs.md — individual work/time entries

STRICT OUTPUT FORMAT. Use EXACTLY the following wrapper, with no extra prose before or after:

<<<CLIENTS>>>
# Clients

## <Client Name>
- **Status:** <Active|Paused|Completed>
- **Engagement:** <short description>
- **Consultants:** [[Name]], [[Name]]
- **Source notes:** [[path/to/note]], [[path/to/note]]

<optional free-form paragraph>

<<<CONSULTANTS>>>
# Consultants

## <Full Name>
- **Role:** <title>
- **Email:** <email or "unknown">
- **Active Engagements:** [[Client]], [[Client]]
- **Source notes:** [[path]]

<<<CALENDAR>>>
# Calendar

## <Event Title>
- **When:** <ISO 8601 timestamp>
- **Duration:** <e.g. 30m, 1h>
- **Attendees:** [[Name]]
- **Client:** [[Client]]
- **Source notes:** [[path]]

<<<WORKLOGS>>>
# Work Logs

## <Consultant / Client / Date>
- **Date:** <YYYY-MM-DD>
- **Consultant:** [[Name]]
- **Client:** [[Client]]
- **Hours:** <decimal>
- **Source notes:** [[path]]

Rules:
- Extract ONLY what is supported by the notes. Do not invent entries.
- Wikilinks in "Source notes" MUST match note paths exactly (minus the .md extension).
- If a section has no entities, emit just the H1 heading and nothing else.
- Deduplicate by name. Merge information from multiple notes for the same entity.
- Do not output anything outside the four delimited blocks.`

func buildUserMessage(notes []Note) string {
	var sb strings.Builder
	sb.WriteString("Here are the notes from this space. Produce the four index files per the system instructions.\n\n")
	for _, n := range notes {
		sb.WriteString("### ")
		sb.WriteString(n.Path)
		sb.WriteString("\n\n")
		sb.WriteString(n.Content)
		sb.WriteString("\n\n---\n\n")
	}
	return sb.String()
}

var delimRE = regexp.MustCompile(`(?m)^<<<(CLIENTS|CONSULTANTS|CALENDAR|WORKLOGS)>>>\s*$`)

// splitResponse carves the model output into the four index files.
func splitResponse(text string) (IndexSet, error) {
	idxs := delimRE.FindAllStringSubmatchIndex(text, -1)
	if len(idxs) != 4 {
		return IndexSet{}, fmt.Errorf("expected 4 delimiters, got %d", len(idxs))
	}
	get := func(i int) string {
		start := idxs[i][1]
		end := len(text)
		if i+1 < len(idxs) {
			end = idxs[i+1][0]
		}
		return strings.TrimSpace(text[start:end])
	}
	set := IndexSet{}
	for i, match := range idxs {
		label := text[match[2]:match[3]]
		content := get(i)
		switch label {
		case "CLIENTS":
			set.Clients = content
		case "CONSULTANTS":
			set.Consultants = content
		case "CALENDAR":
			set.Calendar = content
		case "WORKLOGS":
			set.WorkLogs = content
		}
	}
	return set, nil
}
