// Package indexmd deterministically parses the Markdown "index" files that a
// space's LLM rebuild pipeline produces. The grammar is fixed across the four
// kinds (clients, consultants, calendar, work-logs): one H1 title, then a
// sequence of H2 entity sections, each with a bullet list of bold-labelled
// fields and an optional free-form summary paragraph.
package indexmd

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
)

type Kind string

const (
	KindClients     Kind = "clients"
	KindConsultants Kind = "consultants"
	KindCalendar    Kind = "calendar"
	KindWorkLogs    Kind = "work-logs"
)

func KnownKind(s string) bool {
	switch Kind(s) {
	case KindClients, KindConsultants, KindCalendar, KindWorkLogs:
		return true
	}
	return false
}

// Entity is the type-erased union of row structs. The concrete shape depends
// on Kind. Fields holds the raw key/value map; Name is the H2 heading;
// Summary is the paragraph after the bullet list (if any); SourceNotes is the
// parsed wikilinks from the "Source notes" field.
type Entity struct {
	Name        string            `json:"name"`
	Fields      map[string]string `json:"fields"`
	Summary     string            `json:"summary,omitempty"`
	SourceNotes []string          `json:"source_notes,omitempty"`
}

type Warning struct {
	Entity  string `json:"entity"`
	Message string `json:"message"`
}

type ParseResult struct {
	Kind     Kind      `json:"kind"`
	Entities []Entity  `json:"entities"`
	Warnings []Warning `json:"warnings"`
}

var (
	headingRE  = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
	fieldRE    = regexp.MustCompile(`^\s*-\s+\*\*([^*]+):\*\*\s*(.*)$`)
	wikilinkRE = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
)

// Parse consumes a markdown index file and returns typed entities.
// Unknown fields are preserved (forward-compat). Missing required fields
// produce row-level warnings but do not abort.
func Parse(kind Kind, md string) (ParseResult, error) {
	if !KnownKind(string(kind)) {
		return ParseResult{}, fmt.Errorf("unknown index kind %q", kind)
	}
	res := ParseResult{Kind: kind, Entities: []Entity{}, Warnings: []Warning{}}

	scanner := bufio.NewScanner(strings.NewReader(md))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var cur *Entity
	var summary strings.Builder
	flush := func() {
		if cur == nil {
			return
		}
		cur.Summary = strings.TrimSpace(summary.String())
		res.Entities = append(res.Entities, *cur)
		cur = nil
		summary.Reset()
	}

	for scanner.Scan() {
		line := scanner.Text()
		if m := headingRE.FindStringSubmatch(line); m != nil {
			level := len(m[1])
			title := strings.TrimSpace(m[2])
			if level == 2 {
				flush()
				cur = &Entity{Name: title, Fields: map[string]string{}}
				continue
			}
			if level == 1 {
				// Top-level title; ignore.
				continue
			}
		}
		if cur == nil {
			continue
		}
		if m := fieldRE.FindStringSubmatch(line); m != nil {
			key := strings.TrimSpace(m[1])
			val := strings.TrimSpace(m[2])
			cur.Fields[key] = val
			if strings.EqualFold(key, "Source notes") {
				cur.SourceNotes = append(cur.SourceNotes, extractWikilinks(val)...)
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			if summary.Len() > 0 {
				summary.WriteString("\n")
			}
			continue
		}
		// Non-field, non-blank line after an entity heading → summary text.
		if summary.Len() > 0 {
			summary.WriteString(" ")
		}
		summary.WriteString(strings.TrimSpace(line))
	}
	flush()
	if err := scanner.Err(); err != nil {
		return res, err
	}

	for i := range res.Entities {
		checkRequired(&res, &res.Entities[i], requiredFields(kind))
	}
	return res, nil
}

func extractWikilinks(s string) []string {
	matches := wikilinkRE.FindAllStringSubmatch(s, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

func requiredFields(kind Kind) []string {
	switch kind {
	case KindClients:
		return []string{"Status", "Engagement", "Consultants", "Source notes"}
	case KindConsultants:
		return []string{"Role", "Email", "Active Engagements", "Source notes"}
	case KindCalendar:
		return []string{"When", "Duration", "Attendees", "Client", "Source notes"}
	case KindWorkLogs:
		return []string{"Date", "Consultant", "Client", "Hours", "Source notes"}
	}
	return nil
}

func checkRequired(res *ParseResult, e *Entity, required []string) {
	for _, f := range required {
		if _, ok := e.Fields[f]; !ok {
			res.Warnings = append(res.Warnings, Warning{
				Entity:  e.Name,
				Message: "missing required field: " + f,
			})
		}
	}
}
