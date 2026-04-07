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
