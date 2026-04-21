// Package spaces owns the on-disk layout for a space and the migration from
// the legacy users/<id> + shared/ layout.
package spaces

import (
	"os"
	"path/filepath"
)

// Relative paths inside data/ for a given space.

func Root(spaceID string) string {
	return filepath.Join("spaces", spaceID)
}

func NotesRoot(spaceID string) string {
	return filepath.Join(Root(spaceID), "notes")
}

func IndexDir(spaceID string) string {
	return filepath.Join(Root(spaceID), "_index")
}

func IndexPath(spaceID, kind string) string {
	return filepath.Join(IndexDir(spaceID), kind+".md")
}

func DashboardSettingsPath(spaceID string) string {
	return filepath.Join(Root(spaceID), ".dashboard.json")
}

// EnsureDirs creates notes/ and _index/ for a space under the given dataDir.
func EnsureDirs(dataDir, spaceID string) error {
	for _, rel := range []string{NotesRoot(spaceID), IndexDir(spaceID)} {
		if err := os.MkdirAll(filepath.Join(dataDir, rel), 0755); err != nil {
			return err
		}
	}
	return nil
}
