package mcp

import (
	"errors"
	"strings"

	"slice-consulting/internal/search"
	"slice-consulting/internal/store"
)

var errForbidden = errors.New("path not allowed for this identity")

// ScopedStore wraps a Store and restricts every operation to paths under the
// caller's private user directory or the global shared/ tree.
type ScopedStore struct {
	inner  Store
	userID string
}

func NewScopedStore(inner Store, userID string) *ScopedStore {
	return &ScopedStore{inner: inner, userID: userID}
}

func (s *ScopedStore) allowed(path string) bool {
	p := strings.TrimPrefix(strings.TrimPrefix(path, "/"), "./")
	if p == "" {
		return false
	}
	return p == "users/"+s.userID ||
		strings.HasPrefix(p, "users/"+s.userID+"/") ||
		p == "shared" ||
		strings.HasPrefix(p, "shared/")
}

func (s *ScopedStore) ReadFile(path string) ([]byte, string, error) {
	if !s.allowed(path) {
		return nil, "", errForbidden
	}
	return s.inner.ReadFile(path)
}

func (s *ScopedStore) WriteFile(path string, data []byte, ifMatch string) (string, error) {
	if !s.allowed(path) {
		return "", errForbidden
	}
	return s.inner.WriteFile(path, data, ifMatch)
}

func (s *ScopedStore) CreateFile(path string) error {
	if !s.allowed(path) {
		return errForbidden
	}
	return s.inner.CreateFile(path)
}

func (s *ScopedStore) DeleteFile(path string) error {
	if !s.allowed(path) {
		return errForbidden
	}
	return s.inner.DeleteFile(path)
}

func (s *ScopedStore) ListFiles(dir string) ([]FileEntry, error) {
	if !s.allowed(dir) {
		return nil, errForbidden
	}
	return s.inner.ListFiles(dir)
}

func (s *ScopedStore) IsLocked(path string) bool {
	if !s.allowed(path) {
		return false
	}
	return s.inner.IsLocked(path)
}

// ScopedSearcher restricts search to the caller's own files and shared files.
type ScopedSearcher struct {
	inner  Searcher
	userID string
}

func NewScopedSearcher(inner Searcher, userID string) *ScopedSearcher {
	return &ScopedSearcher{inner: inner, userID: userID}
}

func (s *ScopedSearcher) Search(query, scope string) ([]SearchResult, error) {
	allowed := "users/" + s.userID
	if scope == "" || scope == "." || scope == "/" {
		scope = allowed
	}
	trimmed := strings.TrimPrefix(strings.TrimPrefix(scope, "/"), "./")
	if trimmed != allowed && !strings.HasPrefix(trimmed, allowed+"/") &&
		trimmed != "shared" && !strings.HasPrefix(trimmed, "shared/") {
		return nil, errForbidden
	}
	return s.inner.Search(query, scope)
}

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
