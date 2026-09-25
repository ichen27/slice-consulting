package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Result struct {
	Path    string `json:"path"`
	Snippet string `json:"snippet"`
	Line    int    `json:"line"`
	Score   int    `json:"score"`
}

type Search struct{ root string }

func New(root string) *Search { return &Search{root: root} }

// Search reads the current Markdown snapshot so edits are immediately searchable.
// Symlinks are excluded, including symlinks in the requested scope: a workspace
// path must never become a route to files outside the configured data directory.
func (s *Search) Search(query, scope string) ([]Result, error) {
	if strings.TrimSpace(query) == "" {
		return []Result{}, nil
	}
	clean := filepath.Clean(scope)
	if filepath.IsAbs(scope) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("invalid search scope")
	}
	root, err := filepath.Abs(s.root)
	if err != nil {
		return nil, err
	}
	current := root
	if clean != "." {
		for _, part := range strings.Split(clean, string(filepath.Separator)) {
			current = filepath.Join(current, part)
			info, err := os.Lstat(current)
			if os.IsNotExist(err) {
				return []Result{}, nil
			}
			if err != nil {
				return nil, err
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("symlink search scope is not allowed")
			}
		}
	}
	documents := []Document{}
	err = filepath.WalkDir(current, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != current {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		documents = append(documents, Document{ID: filepath.ToSlash(rel), Text: string(data)})
		return nil
	})
	if os.IsNotExist(err) {
		return []Result{}, nil
	}
	if err != nil {
		return nil, err
	}
	return NewIndex(documents).Rank(query, 50), nil
}
