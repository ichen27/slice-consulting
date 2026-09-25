// Package access defines workspace path boundaries shared by HTTP and MCP.
package access

import (
	"path"
	"strings"
)

// Allowed checks canonical relative paths only. Rejecting traversal before any
// prefix comparison prevents users/alice/../bob from inheriting Alice's access.
func Allowed(roots []string, p string) bool {
	if p == "" || p == "." || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || path.Clean(p) != p {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." || part == "" {
			return false
		}
	}
	for _, root := range roots {
		if p == root || strings.HasPrefix(p, root+"/") {
			return true
		}
	}
	return false
}
