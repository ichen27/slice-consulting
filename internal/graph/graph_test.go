package graph

import (
	"os"
	"path/filepath"
	"testing"
)

func mkFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	full := filepath.Join(root, relPath)
	os.MkdirAll(filepath.Dir(full), 0755)
	os.WriteFile(full, []byte(content), 0644)
}

func TestBuildGraphWithLinks(t *testing.T) {
	root := t.TempDir()

	mkFile(t, root, "users/u1/wiki/concepts/attention.md",
		"# Attention\n\nSee also [Transformer](transformer.md) for how attention is used.\n")
	mkFile(t, root, "users/u1/wiki/concepts/transformer.md",
		"# Transformer\n\nUses [Attention](attention.md) mechanism.\n")
	mkFile(t, root, "users/u1/wiki/concepts/rnn.md",
		"# RNN\n\nOlder architecture, no links to others.\n")

	builder := NewBuilder(root)
	g, err := builder.Build("users/u1/wiki")
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if len(g.Nodes) != 3 {
		t.Errorf("expected 3 nodes, got %d", len(g.Nodes))
	}

	referenceEdges := 0
	for _, e := range g.Edges {
		if e.Relation != "references" {
			continue
		}
		switch {
		case e.Source == "users/u1/wiki/concepts/attention.md" && e.Target == "users/u1/wiki/concepts/transformer.md":
			referenceEdges++
		case e.Source == "users/u1/wiki/concepts/transformer.md" && e.Target == "users/u1/wiki/concepts/attention.md":
			referenceEdges++
		}
	}
	if referenceEdges != 2 {
		t.Errorf("expected 2 explicit reference edges between attention and transformer, got %d", referenceEdges)
	}

	// Check that nodes have labels from headings
	for _, n := range g.Nodes {
		if n.Label == "" {
			t.Errorf("node %s has empty label", n.ID)
		}
		if n.Group == "" {
			t.Errorf("node %s has empty group", n.ID)
		}
	}
}

func TestBuildGraphNoLinks(t *testing.T) {
	root := t.TempDir()

	mkFile(t, root, "users/u1/wiki/concepts/solo.md",
		"# Solo Note\n\nNo links here.\n")

	builder := NewBuilder(root)
	g, err := builder.Build("users/u1/wiki")
	if err != nil {
		t.Fatal(err)
	}

	if len(g.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(g.Nodes))
	}
	if len(g.Edges) != 0 {
		t.Errorf("expected 0 edges, got %d", len(g.Edges))
	}
}

func TestBuildGraphIgnoresExternalLinks(t *testing.T) {
	root := t.TempDir()

	mkFile(t, root, "users/u1/wiki/concepts/test.md",
		"# Test\n\n[Google](https://google.com) and [local](other.md)\n")
	mkFile(t, root, "users/u1/wiki/concepts/other.md",
		"# Other\n\nJust a file.\n")

	builder := NewBuilder(root)
	g, err := builder.Build("users/u1/wiki")
	if err != nil {
		t.Fatal(err)
	}

	referenceEdges := 0
	for _, e := range g.Edges {
		if e.Relation == "references" {
			referenceEdges++
		}
		if e.Source == "https://google.com" || e.Target == "https://google.com" {
			t.Fatalf("unexpected external URL edge found: %+v", e)
		}
	}

	if referenceEdges != 1 {
		t.Errorf("expected 1 explicit reference edge (test->other only, not external), got %d", referenceEdges)
	}
}

func TestGraphDoesNotReadSymlinkedDocuments(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret.md"), []byte("# Secret plan"), 0600)
	os.MkdirAll(filepath.Join(root, "shared"), 0755)
	os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "shared", "link.md"))
	graph, err := NewBuilder(root).Build("shared")
	if err != nil || len(graph.Nodes) != 0 {
		t.Fatalf("symlink content leaked: %+v %v", graph, err)
	}
	os.Symlink(outside, filepath.Join(root, "shared", "external"))
	if _, err := NewBuilder(root).Build("shared/external"); err == nil {
		t.Fatal("symlinked scope accepted")
	}
}
func TestGraphIgnoresRootWideCacheForScopedRequest(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "shared"), 0755)
	os.MkdirAll(filepath.Join(root, "graphify-out"), 0755)
	os.WriteFile(filepath.Join(root, "graphify-out", "graph.json"), []byte(`{"nodes":[{"id":"private","label":"Secret plan"}]}`), 0600)
	graph, err := NewBuilder(root).Build("shared")
	if err != nil || len(graph.Nodes) != 0 {
		t.Fatalf("unscoped cache leaked: %+v %v", graph, err)
	}
}
