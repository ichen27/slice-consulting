package search

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSearchFindsMatchingFiles(t *testing.T) {
	root := t.TempDir()

	mkFile(t, root, "wiki/concepts/attention.md", "# Attention\n\nThe attention mechanism allows models to focus on relevant parts of the input.\n")
	mkFile(t, root, "wiki/concepts/transformer.md", "# Transformer\n\nTransformers use self-attention to process sequences in parallel.\n")
	mkFile(t, root, "wiki/concepts/rnn.md", "# RNN\n\nRecurrent neural networks process sequences one step at a time.\n")

	s := New(root)
	results, err := s.Search("attention", "wiki")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 results (attention.md and transformer.md), got %d", len(results))
	}

	for _, r := range results {
		if r.Snippet == "" {
			t.Errorf("expected snippet for %s", r.Path)
		}
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	root := t.TempDir()
	s := New(root)

	results, err := s.Search("", "wiki")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty query, got %d", len(results))
	}
}

func TestSearchNoResults(t *testing.T) {
	root := t.TempDir()
	mkFile(t, root, "wiki/concepts/attention.md", "# Attention\n\nFocusing mechanism.\n")

	s := New(root)
	results, err := s.Search("quantum", "wiki")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func mkFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	full := filepath.Join(root, relPath)
	os.MkdirAll(filepath.Dir(full), 0755)
	os.WriteFile(full, []byte(content), 0644)
}

func TestSearchRanksMultiwordQuery(t *testing.T) {
	root := t.TempDir()
	mkFile(t, root, "shared/release.md", "# Release owner\nMorgan owns the release checklist and rollback procedure.")
	mkFile(t, root, "shared/lunch.md", "# Lunch\nMorgan likes noodles.")
	results, err := New(root).Search("Who owns release rollback?", "shared")
	if err != nil || len(results) == 0 || results[0].Path != "shared/release.md" {
		t.Fatalf("missing natural-language result: %+v %v", results, err)
	}
}

func TestSearchRejectsEscapingScope(t *testing.T) {
	root := t.TempDir()
	mkFile(t, root, "shared/note.md", "private")
	for _, scope := range []string{"../", filepath.Dir(root), "shared/../../"} {
		if _, err := New(root).Search("private", scope); err == nil {
			t.Errorf("accepted escaping scope %q", scope)
		}
	}
}

func TestSearchDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	mkFile(t, outside, "secret.md", "secret")
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}
	got, err := New(root).Search("secret", ".")
	if err != nil || len(got) != 0 {
		t.Fatalf("symlink leaked: %+v %v", got, err)
	}
}

func TestSearchStableTiesAndUnicode(t *testing.T) {
	root := t.TempDir()
	mkFile(t, root, "b.md", "# Café\nCafé planning 東京")
	mkFile(t, root, "a.md", "# Café\nCafé planning 東京")
	got, err := New(root).Search("CAFÉ 東京", ".")
	if err != nil || len(got) != 2 || got[0].Path != "a.md" {
		t.Fatalf("unstable or Unicode query lost: %+v %v", got, err)
	}
}
