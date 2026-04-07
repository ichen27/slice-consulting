package graph

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Node struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Group string `json:"group"`
	Links int    `json:"links"`
}

type Edge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

var linkRegex = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)

type Builder struct {
	root string
}

func NewBuilder(root string) *Builder {
	return &Builder{root: root}
}

func (b *Builder) Build(scope string) (*Graph, error) {
	scopePath := filepath.Join(b.root, scope)

	// Collect all .md files
	files := map[string]bool{}
	err := filepath.WalkDir(scopePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			rel, _ := filepath.Rel(b.root, path)
			files[rel] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Build nodes and edges
	nodes := make(map[string]*Node)
	var edges []Edge

	for filePath := range files {
		label := extractTitle(filepath.Join(b.root, filePath))
		if label == "" {
			label = strings.TrimSuffix(filepath.Base(filePath), ".md")
		}

		group := extractGroup(filePath, scope)

		nodes[filePath] = &Node{
			ID:    filePath,
			Label: label,
			Group: group,
			Links: 0,
		}
	}

	// Extract links
	for filePath := range files {
		fullPath := filepath.Join(b.root, filePath)
		links := extractLinks(fullPath, filePath)

		for _, targetRel := range links {
			// Resolve relative link against file's directory
			dir := filepath.Dir(filePath)
			resolved := filepath.Clean(filepath.Join(dir, targetRel))

			if files[resolved] && resolved != filePath {
				edges = append(edges, Edge{Source: filePath, Target: resolved})
				if n, ok := nodes[filePath]; ok {
					n.Links++
				}
				if n, ok := nodes[resolved]; ok {
					n.Links++
				}
			}
		}
	}

	// Convert to slices
	nodeSlice := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		nodeSlice = append(nodeSlice, *n)
	}

	if edges == nil {
		edges = []Edge{}
	}

	return &Graph{Nodes: nodeSlice, Edges: edges}, nil
}

func extractTitle(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return ""
}

func extractGroup(filePath, scope string) string {
	// Get path relative to scope
	rel := strings.TrimPrefix(filePath, scope+"/")
	if rel == filePath {
		rel = strings.TrimPrefix(filePath, scope)
	}
	rel = strings.TrimPrefix(rel, "/")

	parts := strings.SplitN(rel, "/", 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return "other"
}

func extractLinks(fullPath, filePath string) []string {
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil
	}

	matches := linkRegex.FindAllStringSubmatch(string(data), -1)
	var links []string
	for _, m := range matches {
		target := m[2]
		// Skip external URLs and anchors
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
			strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		// Only .md files
		if strings.HasSuffix(target, ".md") {
			links = append(links, target)
		}
	}
	return links
}
