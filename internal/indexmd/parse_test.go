package indexmd

import "testing"

const clientsGolden = `# Clients

## Acme Corp
- **Status:** Active
- **Engagement:** Redesign Q2
- **Consultants:** [[Alice Chen]], [[Bob Patel]]
- **Source notes:** [[clients/acme/kickoff]], [[clients/acme/review-apr]]

Rebranding + site relaunch. Kickoff 2026-03-14.

## Globex
- **Status:** Paused
- **Engagement:** Security audit
- **Consultants:** [[Bob Patel]]
- **Source notes:** [[clients/globex/scope]]
`

func TestParseClients(t *testing.T) {
	res, err := Parse(KindClients, clientsGolden)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entities) != 2 {
		t.Fatalf("expected 2 entities, got %d", len(res.Entities))
	}
	acme := res.Entities[0]
	if acme.Name != "Acme Corp" {
		t.Errorf("name = %q", acme.Name)
	}
	if acme.Fields["Status"] != "Active" {
		t.Errorf("status = %q", acme.Fields["Status"])
	}
	if len(acme.SourceNotes) != 2 {
		t.Errorf("source notes = %v", acme.SourceNotes)
	}
	if acme.SourceNotes[0] != "clients/acme/kickoff" {
		t.Errorf("first source note = %q", acme.SourceNotes[0])
	}
	if acme.Summary == "" {
		t.Error("expected summary")
	}
	if len(res.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", res.Warnings)
	}
}

func TestParseMissingFieldWarns(t *testing.T) {
	md := `# Clients

## Incomplete
- **Status:** Active
`
	res, err := Parse(KindClients, md)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entities) != 1 {
		t.Fatalf("expected 1 entity")
	}
	if len(res.Warnings) == 0 {
		t.Error("expected warnings for missing fields")
	}
}

func TestParseUnknownKindErrors(t *testing.T) {
	_, err := Parse(Kind("bogus"), "# X")
	if err == nil {
		t.Error("expected error for unknown kind")
	}
}

func TestParseEmptyIsValid(t *testing.T) {
	res, err := Parse(KindConsultants, "# Consultants\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entities) != 0 {
		t.Errorf("expected 0 entities, got %d", len(res.Entities))
	}
}

func TestParseWorkLogs(t *testing.T) {
	md := `# Work Logs

## Alice / Acme / 2026-04-10
- **Date:** 2026-04-10
- **Consultant:** [[Alice Chen]]
- **Client:** [[Acme Corp]]
- **Hours:** 3.5
- **Source notes:** [[logs/2026-04-10-acme]]
`
	res, err := Parse(KindWorkLogs, md)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entities) != 1 || len(res.Warnings) != 0 {
		t.Fatalf("entities=%d warnings=%v", len(res.Entities), res.Warnings)
	}
	if res.Entities[0].Fields["Hours"] != "3.5" {
		t.Errorf("hours = %q", res.Entities[0].Fields["Hours"])
	}
}
