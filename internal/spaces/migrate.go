package spaces

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
)

// MigrateLegacyLayout moves data/users/<id>/* to data/spaces/personal-<id>/notes/*
// and data/shared/* to data/spaces/shared-default/notes/*, creating DB rows as
// needed. Idempotent; safe to call on a partially-migrated tree but NOT called
// automatically. Invoke from an admin command once operators are ready.
func MigrateLegacyLayout(db *sql.DB, dataDir string) error {
	userIDs, err := listUserIDs(db)
	if err != nil {
		return err
	}

	// Per-user personal spaces.
	for _, uid := range userIDs {
		spaceID := "personal-" + uid
		if err := ensureSpaceRow(db, spaceID, spaceID, "Personal", uid, "personal"); err != nil {
			return fmt.Errorf("ensure personal space for %s: %w", uid, err)
		}
		if err := ensureMember(db, spaceID, uid, "owner"); err != nil {
			return err
		}
		if err := EnsureDirs(dataDir, spaceID); err != nil {
			return err
		}
		src := filepath.Join(dataDir, "users", uid)
		dst := filepath.Join(dataDir, NotesRoot(spaceID))
		if err := moveContents(src, dst); err != nil {
			return fmt.Errorf("move %s: %w", src, err)
		}
	}

	// Shared default.
	if len(userIDs) > 0 {
		spaceID := "shared-default"
		owner := userIDs[0]
		if err := ensureSpaceRow(db, spaceID, spaceID, "Shared", owner, "shared"); err != nil {
			return err
		}
		for _, uid := range userIDs {
			role := "editor"
			if uid == owner {
				role = "owner"
			}
			if err := ensureMember(db, spaceID, uid, role); err != nil {
				return err
			}
		}
		if err := EnsureDirs(dataDir, spaceID); err != nil {
			return err
		}
		src := filepath.Join(dataDir, "shared")
		dst := filepath.Join(dataDir, NotesRoot(spaceID))
		if err := moveContents(src, dst); err != nil {
			return fmt.Errorf("move shared: %w", err)
		}
	}
	return nil
}

func listUserIDs(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT id FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func ensureSpaceRow(db *sql.DB, id, slug, name, ownerID, kind string) error {
	var existing string
	err := db.QueryRow(`SELECT id FROM spaces WHERE id = ?`, id).Scan(&existing)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	_, err = db.Exec(
		`INSERT INTO spaces (id, slug, name, created_by, kind) VALUES (?, ?, ?, ?, ?)`,
		id, slug, name, ownerID, kind,
	)
	return err
}

func ensureMember(db *sql.DB, spaceID, userID, role string) error {
	_, err := db.Exec(
		`INSERT OR IGNORE INTO space_members (space_id, user_id, role) VALUES (?, ?, ?)`,
		spaceID, userID, role,
	)
	return err
}

// moveContents moves every direct child of src into dst. src itself is removed
// afterwards if empty. Missing src is treated as success.
func moveContents(src, dst string) error {
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return nil
	}
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		from := filepath.Join(src, e.Name())
		to := filepath.Join(dst, e.Name())
		if _, err := os.Stat(to); err == nil {
			// Destination collision — leave the source in place so the
			// operator can reconcile rather than silently clobbering.
			continue
		}
		if err := os.Rename(from, to); err != nil {
			return err
		}
	}
	// Best-effort cleanup of the (now empty) src.
	_ = os.Remove(src)
	return nil
}
