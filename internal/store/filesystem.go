package store

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrETagMismatch = errors.New("ETag mismatch")
	ErrInvalidPath  = errors.New("invalid path")
	ErrNotFound     = errors.New("file not found")
)

type FileEntry struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
}

type Filesystem struct {
	root string
}

func NewFilesystem(root string) *Filesystem {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		absRoot = root
	}
	return &Filesystem{root: absRoot}
}

func (f *Filesystem) resolvePath(relPath string) (string, error) {
	cleaned := filepath.Clean(relPath)
	if strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		return "", ErrInvalidPath
	}
	full := filepath.Join(f.root, cleaned)
	if !strings.HasPrefix(full, f.root) {
		return "", ErrInvalidPath
	}
	// Refuse links in existing path components, including the final file. Data
	// directories are operator-owned; the API never creates symbolic links.
	current := f.root
	for _, part := range strings.Split(cleaned, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", ErrInvalidPath
		}
	}
	return full, nil
}

func computeETag(data []byte) string {
	h := sha256.Sum256(data)
	return fmt.Sprintf(`"%x"`, h[:8])
}

func (f *Filesystem) ReadFile(relPath string) ([]byte, string, error) {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return nil, "", err
	}

	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", ErrNotFound
		}
		return nil, "", err
	}

	return data, computeETag(data), nil
}

func (f *Filesystem) WriteFile(relPath string, data []byte, ifMatch string) (string, error) {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return "", err
	}

	if ifMatch != "" {
		existing, err := os.ReadFile(full)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		if err == nil {
			currentETag := computeETag(existing)
			if currentETag != ifMatch {
				return "", ErrETagMismatch
			}
		}
	}

	dir := filepath.Dir(full)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	if err := os.WriteFile(full, data, 0644); err != nil {
		return "", err
	}

	return computeETag(data), nil
}

// CreateFile creates only absent files; O_EXCL closes the check-then-write race.
func (f *Filesystem) CreateFile(relPath string) error {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		return err
	}
	file, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	return file.Close()
}

func (f *Filesystem) DeleteFile(relPath string) error {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return err
	}
	return os.Remove(full)
}

func (f *Filesystem) ListFiles(relDir string) ([]FileEntry, error) {
	full, err := f.resolvePath(relDir)
	if err != nil {
		return nil, err
	}

	if _, statErr := os.Stat(full); os.IsNotExist(statErr) {
		return []FileEntry{}, nil
	}

	dirEntries, err := os.ReadDir(full)
	if err != nil {
		return nil, err
	}

	entries := make([]FileEntry, 0)
	for _, d := range dirEntries {
		name := d.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		entries = append(entries, FileEntry{
			Path:  filepath.Join(relDir, name),
			Name:  name,
			IsDir: d.IsDir(),
		})
	}
	return entries, nil
}

func (f *Filesystem) CreateLockfile(relPath string) error {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return err
	}

	dir := filepath.Dir(full)
	name := filepath.Base(full)
	lockPath := filepath.Join(dir, "."+name+".lock")

	file, err := os.Create(lockPath)
	if err != nil {
		return err
	}
	return file.Close()
}

func (f *Filesystem) RemoveLockfile(relPath string) error {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return err
	}

	dir := filepath.Dir(full)
	name := filepath.Base(full)
	lockPath := filepath.Join(dir, "."+name+".lock")

	return os.Remove(lockPath)
}

func (f *Filesystem) IsDir(relPath string) bool {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return false
	}
	info, err := os.Stat(full)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func (f *Filesystem) RenameFile(oldRel, newRel string) error {
	oldFull, err := f.resolvePath(oldRel)
	if err != nil {
		return err
	}
	newFull, err := f.resolvePath(newRel)
	if err != nil {
		return err
	}
	if _, err := os.Stat(oldFull); os.IsNotExist(err) {
		return ErrNotFound
	}
	// Ensure parent of destination exists
	if err := os.MkdirAll(filepath.Dir(newFull), 0755); err != nil {
		return err
	}
	return os.Rename(oldFull, newFull)
}

func (f *Filesystem) DeleteDir(relPath string) error {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return err
	}
	if _, err := os.Stat(full); os.IsNotExist(err) {
		return ErrNotFound
	}
	return os.RemoveAll(full)
}

func (f *Filesystem) IsLocked(relPath string) bool {
	full, err := f.resolvePath(relPath)
	if err != nil {
		return false
	}

	dir := filepath.Dir(full)
	name := filepath.Base(full)
	lockPath := filepath.Join(dir, "."+name+".lock")

	_, err = os.Stat(lockPath)
	return err == nil
}

func (f *Filesystem) InitVault(vaultPath string) error {
	dirs := []string{
		"raw/articles",
		"raw/papers",
		"raw/images",
		"raw/repos",
		"wiki/concepts",
		"wiki/summaries",
		"wiki/connections",
		"output/queries",
		"output/reports",
	}

	for _, d := range dirs {
		full := filepath.Join(f.root, vaultPath, d)
		if err := os.MkdirAll(full, 0755); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
	}

	indexPath := filepath.Join(f.root, vaultPath, "wiki/_index.md")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		content := "# Knowledge Base Index\n\n_This index is auto-maintained by LLM agents. Do not edit manually._\n\n## Concepts\n\n_(no articles yet)_\n\n## Summaries\n\n_(no summaries yet)_\n"
		if err := os.WriteFile(indexPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("create _index.md: %w", err)
		}
	}

	return nil
}
