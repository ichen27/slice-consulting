package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadWriteFileWithETag(t *testing.T) {
	root := t.TempDir()
	fs := NewFilesystem(root)

	etag, err := fs.WriteFile("users/u1/notes/hello.md", []byte("# Hello\n"), "")
	if err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if etag == "" {
		t.Fatal("expected non-empty ETag")
	}

	content, readEtag, err := fs.ReadFile("users/u1/notes/hello.md")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(content) != "# Hello\n" {
		t.Errorf("content mismatch: %q", content)
	}
	if readEtag != etag {
		t.Errorf("ETag mismatch: write=%s read=%s", etag, readEtag)
	}

	etag2, err := fs.WriteFile("users/u1/notes/hello.md", []byte("# Updated\n"), etag)
	if err != nil {
		t.Fatalf("WriteFile with matching ETag failed: %v", err)
	}

	_, err = fs.WriteFile("users/u1/notes/hello.md", []byte("# Stale\n"), etag)
	if err != ErrETagMismatch {
		t.Errorf("expected ErrETagMismatch, got: %v", err)
	}

	_, err = fs.WriteFile("users/u1/notes/hello.md", []byte("# No check\n"), "")
	if err != nil {
		t.Fatalf("WriteFile with empty ETag failed: %v", err)
	}

	_ = etag2
}

func TestListFiles(t *testing.T) {
	root := t.TempDir()
	fs := NewFilesystem(root)

	fs.WriteFile("shared/team/doc1.md", []byte("# Doc 1\n"), "")
	fs.WriteFile("shared/team/doc2.md", []byte("# Doc 2\n"), "")
	fs.WriteFile("shared/team/sub/doc3.md", []byte("# Doc 3\n"), "")

	entries, err := fs.ListFiles("shared/team")
	if err != nil {
		t.Fatalf("ListFiles failed: %v", err)
	}
	if len(entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(entries))
	}
}

func TestPathTraversalBlocked(t *testing.T) {
	root := t.TempDir()
	fs := NewFilesystem(root)

	_, _, err := fs.ReadFile("../../../etc/passwd")
	if err != ErrInvalidPath {
		t.Errorf("expected ErrInvalidPath for traversal, got: %v", err)
	}

	_, err = fs.WriteFile("../outside.md", []byte("hack"), "")
	if err != ErrInvalidPath {
		t.Errorf("expected ErrInvalidPath for traversal, got: %v", err)
	}
}

func TestLockfileCreateAndRemove(t *testing.T) {
	root := t.TempDir()
	fs := NewFilesystem(root)

	fs.WriteFile("users/u1/doc.md", []byte("content"), "")

	err := fs.CreateLockfile("users/u1/doc.md")
	if err != nil {
		t.Fatalf("CreateLockfile failed: %v", err)
	}

	lockPath := filepath.Join(root, "users/u1/.doc.md.lock")
	if _, err := os.Stat(lockPath); os.IsNotExist(err) {
		t.Error("lockfile not created on disk")
	}

	if !fs.IsLocked("users/u1/doc.md") {
		t.Error("expected IsLocked to return true")
	}

	err = fs.RemoveLockfile("users/u1/doc.md")
	if err != nil {
		t.Fatalf("RemoveLockfile failed: %v", err)
	}

	if fs.IsLocked("users/u1/doc.md") {
		t.Error("expected IsLocked to return false after removal")
	}
}

func TestDeleteFile(t *testing.T) {
	root := t.TempDir()
	fs := NewFilesystem(root)

	fs.WriteFile("users/u1/todelete.md", []byte("bye"), "")

	err := fs.DeleteFile("users/u1/todelete.md")
	if err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}

	_, _, err = fs.ReadFile("users/u1/todelete.md")
	if err == nil {
		t.Error("expected error reading deleted file")
	}
}

func TestInitVault(t *testing.T) {
	root := t.TempDir()
	fs := NewFilesystem(root)

	err := fs.InitVault("users/u1")
	if err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	dirs := []string{
		"users/u1/raw/articles",
		"users/u1/raw/papers",
		"users/u1/raw/images",
		"users/u1/wiki/concepts",
		"users/u1/wiki/summaries",
		"users/u1/wiki/connections",
		"users/u1/output/queries",
		"users/u1/output/reports",
	}
	for _, d := range dirs {
		full := filepath.Join(root, d)
		info, err := os.Stat(full)
		if os.IsNotExist(err) {
			t.Errorf("directory %s not created", d)
		} else if !info.IsDir() {
			t.Errorf("%s is not a directory", d)
		}
	}

	indexPath := filepath.Join(root, "users/u1/wiki/_index.md")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		t.Error("_index.md not created")
	}
}

func TestSymlinksCannotEscapeWorkspace(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	f := NewFilesystem(root)
	if _, _, err := f.ReadFile("link/secret.md"); err == nil {
		t.Fatal("read through symlink")
	}
	if _, err := f.WriteFile("link/new.md", []byte("overwrite"), ""); err == nil {
		t.Fatal("write through symlink")
	}
}
