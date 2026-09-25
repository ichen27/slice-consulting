package access

import "testing"

func TestAllowedScopes(t *testing.T) {
	roots := []string{"users/alice", "shared", "spaces/engineering"}
	for _, path := range []string{"users/alice/a.md", "shared/a.md", "spaces/engineering/notes/a.md"} {
		if !Allowed(roots, path) {
			t.Errorf("denied %s", path)
		}
	}
	for _, path := range []string{"users/alice/../bob/secret.md", "users/alice2/a.md", "spaces/private/a.md", "/shared/a.md", "shared/../../secret", ".", "shared/./a.md"} {
		if Allowed(roots, path) {
			t.Errorf("allowed %s", path)
		}
	}
}
