package mcp

import (
	"slice-consulting/internal/search"
	"slice-consulting/internal/store"
)

// FilesystemAdapter wraps store.Filesystem to implement the Store interface.
type FilesystemAdapter struct {
	fs *store.Filesystem
}

// NewFilesystemAdapter creates a new FilesystemAdapter.
func NewFilesystemAdapter(fs *store.Filesystem) *FilesystemAdapter {
	return &FilesystemAdapter{fs: fs}
}

func (a *FilesystemAdapter) ReadFile(path string) ([]byte, string, error) {
	return a.fs.ReadFile(path)
}

func (a *FilesystemAdapter) WriteFile(path string, data []byte, ifMatch string) (string, error) {
	return a.fs.WriteFile(path, data, ifMatch)
}

func (a *FilesystemAdapter) CreateFile(path string) error {
	_, err := a.fs.WriteFile(path, []byte{}, "")
	return err
}

func (a *FilesystemAdapter) DeleteFile(path string) error {
	return a.fs.DeleteFile(path)
}

func (a *FilesystemAdapter) ListFiles(dir string) ([]FileEntry, error) {
	entries, err := a.fs.ListFiles(dir)
	if err != nil {
		return nil, err
	}
	result := make([]FileEntry, len(entries))
	for i, e := range entries {
		result[i] = FileEntry{
			Path:  e.Path,
			Name:  e.Name,
			IsDir: e.IsDir,
		}
	}
	return result, nil
}

func (a *FilesystemAdapter) IsLocked(path string) bool {
	return a.fs.IsLocked(path)
}

// SearchAdapter wraps search.Search to implement the Searcher interface.
type SearchAdapter struct {
	svc *search.Search
}

// NewSearchAdapter creates a new SearchAdapter.
func NewSearchAdapter(svc *search.Search) *SearchAdapter {
	return &SearchAdapter{svc: svc}
}

func (a *SearchAdapter) Search(query, scope string) ([]SearchResult, error) {
	results, err := a.svc.Search(query, scope)
	if err != nil {
		return nil, err
	}
	out := make([]SearchResult, len(results))
	for i, r := range results {
		out[i] = SearchResult{
			Path:    r.Path,
			Snippet: r.Snippet,
			Line:    r.Line,
			Score:   r.Score,
		}
	}
	return out, nil
}
