package dashboard

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"slice-consulting/internal/indexmd"
	"slice-consulting/internal/spaces"
)

func TestRebuildWithMockProducesParseableIndexes(t *testing.T) {
	dir := t.TempDir()
	spaceID := "personal-u1"
	if err := spaces.EnsureDirs(dir, spaceID); err != nil {
		t.Fatal(err)
	}
	notesDir := filepath.Join(dir, spaces.NotesRoot(spaceID))
	if err := os.WriteFile(filepath.Join(notesDir, "note1.md"), []byte("# note1\n"), 0644); err != nil {
		t.Fatal(err)
	}

	e := NewEngine(dir, &MockLLMClient{})
	if err := e.Rebuild(context.Background(), spaceID); err != nil {
		t.Fatalf("rebuild: %v", err)
	}

	for _, kind := range []indexmd.Kind{indexmd.KindClients, indexmd.KindConsultants, indexmd.KindCalendar, indexmd.KindWorkLogs} {
		path := filepath.Join(dir, spaces.IndexPath(spaceID, string(kind)))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", kind, err)
		}
		res, err := indexmd.Parse(kind, string(data))
		if err != nil {
			t.Errorf("parse %s: %v", kind, err)
		}
		if len(res.Entities) == 0 {
			t.Errorf("kind %s: expected at least one entity from mock", kind)
		}
	}

	s, err := e.LoadSettings(spaceID)
	if err != nil {
		t.Fatal(err)
	}
	if s.LastRebuildStatus != "ok" {
		t.Errorf("status = %q", s.LastRebuildStatus)
	}
}
