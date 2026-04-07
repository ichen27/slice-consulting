package search

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Result struct {
	Path    string `json:"path"`
	Snippet string `json:"snippet"`
	Line    int    `json:"line"`
	Score   int    `json:"score"`
}

type Search struct {
	root string
}

func New(root string) *Search {
	return &Search{root: root}
}

func (s *Search) Search(query, scope string) ([]Result, error) {
	if query == "" {
		return nil, nil
	}

	queryLower := strings.ToLower(query)
	scopePath := filepath.Join(s.root, scope)

	var results []Result

	err := filepath.WalkDir(scopePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		content := string(data)
		contentLower := strings.ToLower(content)
		count := strings.Count(contentLower, queryLower)

		if count == 0 {
			return nil
		}

		lines := strings.Split(content, "\n")
		snippetLine := ""
		lineNum := 0
		for i, line := range lines {
			if strings.Contains(strings.ToLower(line), queryLower) {
				snippetLine = line
				lineNum = i + 1
				break
			}
		}

		snippet := snippetLine
		if len(snippet) > 150 {
			idx := strings.Index(strings.ToLower(snippet), queryLower)
			start := idx - 50
			if start < 0 {
				start = 0
			}
			end := start + 150
			if end > len(snippet) {
				end = len(snippet)
			}
			snippet = snippet[start:end]
			if start > 0 {
				snippet = "..." + snippet
			}
			if end < len(snippetLine) {
				snippet = snippet + "..."
			}
		}

		rel, _ := filepath.Rel(s.root, path)
		results = append(results, Result{
			Path:    rel,
			Snippet: snippet,
			Line:    lineNum,
			Score:   count,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > 50 {
		results = results[:50]
	}

	return results, nil
}
