package db

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	DB *sql.DB
}

func Open(path string) (*Database, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return &Database{DB: db}, nil
}

func (d *Database) Close() error {
	return d.DB.Close()
}

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL DEFAULT '',
		avatar_url TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS oauth_accounts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		provider TEXT NOT NULL,
		provider_id TEXT NOT NULL,
		UNIQUE(provider, provider_id)
	);

	CREATE TABLE IF NOT EXISTS refresh_tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		token_hash TEXT UNIQUE NOT NULL,
		device_info TEXT NOT NULL DEFAULT '',
		expires_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS api_keys (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		key_hash TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_used_at DATETIME
	);
	-- idempotent column add for existing databases
	CREATE INDEX IF NOT EXISTS idx_api_keys_user ON api_keys(user_id);

	CREATE TABLE IF NOT EXISTS spaces (
		id TEXT PRIMARY KEY,
		slug TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		created_by TEXT NOT NULL REFERENCES users(id),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS space_members (
		space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		role TEXT NOT NULL CHECK(role IN ('owner', 'editor', 'viewer')),
		PRIMARY KEY (space_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS chat_threads (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		title TEXT NOT NULL DEFAULT 'New chat',
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_chat_threads_user ON chat_threads(user_id, updated_at DESC);

	CREATE TABLE IF NOT EXISTS chat_messages (
		id TEXT PRIMARY KEY,
		thread_id TEXT NOT NULL REFERENCES chat_threads(id) ON DELETE CASCADE,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		tool_calls TEXT,
		tool_call_id TEXT,
		created_at INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_chat_messages_thread ON chat_messages(thread_id, created_at);

	CREATE TABLE IF NOT EXISTS user_llm_settings (
		user_id TEXT PRIMARY KEY,
		provider TEXT NOT NULL,
		model TEXT NOT NULL,
		api_key_encrypted BLOB,
		base_url TEXT,
		updated_at INTEGER NOT NULL
	);
	`
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	// Additive migrations: duplicate-column errors on re-run are ignored.
	_, _ = db.Exec(`ALTER TABLE api_keys ADD COLUMN last_used_at DATETIME`)
	_, _ = db.Exec(`ALTER TABLE spaces ADD COLUMN kind TEXT NOT NULL DEFAULT 'shared'`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_space_members_user ON space_members(user_id)`)
	return nil
}

// Space represents a row from spaces joined with the caller's membership role.
type Space struct {
	ID        string
	Slug      string
	Name      string
	Kind      string // 'personal' | 'shared'
	CreatedBy string
	CreatedAt time.Time
	Role      string // caller's role, empty if not queried in a member context
}

// PersonalSpaceID is the deterministic id for a user's personal space.
func PersonalSpaceID(userID string) string {
	return "personal-" + userID
}

// EnsurePersonalSpace creates the user's personal space if it does not exist.
// Safe to call on every login. Returns the space id.
func (d *Database) EnsurePersonalSpace(userID string) (string, error) {
	id := PersonalSpaceID(userID)
	var existing string
	err := d.DB.QueryRow(`SELECT id FROM spaces WHERE id = ?`, id).Scan(&existing)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	tx, err := d.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO spaces (id, slug, name, created_by, kind) VALUES (?, ?, ?, ?, 'personal')`,
		id, id, "Personal", userID,
	); err != nil {
		return "", err
	}
	if _, err := tx.Exec(
		`INSERT INTO space_members (space_id, user_id, role) VALUES (?, ?, 'owner')`,
		id, userID,
	); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return id, nil
}

// UpdateSpaceName sets the display name of a space.
func (d *Database) UpdateSpaceName(spaceID, name string) error {
	_, err := d.DB.Exec(`UPDATE spaces SET name = ? WHERE id = ?`, name, spaceID)
	return err
}

// EnsureSharedSpace creates a shared space with the given id/slug/name if it
// doesn't exist, adds ownerUserID as owner, and returns the id. Idempotent.
func (d *Database) EnsureSharedSpace(id, name, ownerUserID string) error {
	tx, err := d.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var existing string
	err = tx.QueryRow(`SELECT id FROM spaces WHERE id = ?`, id).Scan(&existing)
	if err == sql.ErrNoRows {
		if _, err := tx.Exec(
			`INSERT INTO spaces (id, slug, name, created_by, kind) VALUES (?, ?, ?, ?, 'shared')`,
			id, id, name, ownerUserID,
		); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO space_members (space_id, user_id, role) VALUES (?, ?, 'owner')`,
		id, ownerUserID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

// IsSpaceMember reports whether the user is a member of the given space.
func (d *Database) IsSpaceMember(spaceID, userID string) (bool, error) {
	var one int
	err := d.DB.QueryRow(
		`SELECT 1 FROM space_members WHERE space_id = ? AND user_id = ?`,
		spaceID, userID,
	).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// GetSpace returns a space by id, with the caller's role if they are a member
// (empty Role if not). Returns sql.ErrNoRows if the space does not exist.
func (d *Database) GetSpace(spaceID, callerUserID string) (*Space, error) {
	var s Space
	var role sql.NullString
	err := d.DB.QueryRow(`
		SELECT s.id, s.slug, s.name, COALESCE(s.kind, 'shared'), s.created_by, s.created_at, sm.role
		FROM spaces s
		LEFT JOIN space_members sm ON sm.space_id = s.id AND sm.user_id = ?
		WHERE s.id = ?
	`, callerUserID, spaceID).Scan(&s.ID, &s.Slug, &s.Name, &s.Kind, &s.CreatedBy, &s.CreatedAt, &role)
	if err != nil {
		return nil, err
	}
	if role.Valid {
		s.Role = role.String
	}
	return &s, nil
}

// ListUserSpaces returns every space the user is a member of, ordered so that
// the personal space comes first and shared spaces follow by name.
func (d *Database) ListUserSpaces(userID string) ([]Space, error) {
	rows, err := d.DB.Query(`
		SELECT s.id, s.slug, s.name, COALESCE(s.kind, 'shared'), s.created_by, s.created_at, sm.role
		FROM spaces s
		JOIN space_members sm ON sm.space_id = s.id
		WHERE sm.user_id = ?
		ORDER BY CASE WHEN s.kind = 'personal' THEN 0 ELSE 1 END, s.name
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Space
	for rows.Next() {
		var s Space
		if err := rows.Scan(&s.ID, &s.Slug, &s.Name, &s.Kind, &s.CreatedBy, &s.CreatedAt, &s.Role); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// APIKey is a row from api_keys (never contains plaintext).
type APIKey struct {
	ID         int64
	UserID     string
	Name       string
	CreatedAt  time.Time
	LastUsedAt sql.NullTime
}

func hashToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// CreateAPIKey generates a new token, stores the hash, and returns the plaintext
// (caller must show it to the user once — it is unrecoverable after this call).
func (d *Database) CreateAPIKey(userID, name string) (plaintext string, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plaintext = "slice_" + base64.RawURLEncoding.EncodeToString(raw)
	_, err = d.DB.Exec(
		"INSERT INTO api_keys (user_id, key_hash, name) VALUES (?, ?, ?)",
		userID, hashToken(plaintext), name,
	)
	if err != nil {
		return "", err
	}
	return plaintext, nil
}

// GetUserByAPIKey resolves a plaintext token to its owner and bumps last_used_at.
// Returns sql.ErrNoRows if the token is unknown or revoked.
func (d *Database) GetUserByAPIKey(plaintext string) (*User, error) {
	var u User
	var keyID int64
	err := d.DB.QueryRow(`
		SELECT k.id, u.id, u.email, u.name, u.avatar_url
		FROM api_keys k JOIN users u ON u.id = k.user_id
		WHERE k.key_hash = ?
	`, hashToken(plaintext)).Scan(&keyID, &u.ID, &u.Email, &u.Name, &u.AvatarURL)
	if err != nil {
		return nil, err
	}
	_, _ = d.DB.Exec("UPDATE api_keys SET last_used_at = CURRENT_TIMESTAMP WHERE id = ?", keyID)
	return &u, nil
}

func (d *Database) ListAPIKeys(userID string) ([]APIKey, error) {
	rows, err := d.DB.Query(
		"SELECT id, user_id, name, created_at, last_used_at FROM api_keys WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []APIKey
	for rows.Next() {
		var k APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.Name, &k.CreatedAt, &k.LastUsedAt); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// DeleteAPIKey revokes a token. Requires userID to prevent cross-user deletes.
func (d *Database) DeleteAPIKey(id int64, userID string) error {
	res, err := d.DB.Exec("DELETE FROM api_keys WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

type User struct {
	ID        string
	Email     string
	Name      string
	AvatarURL string
}

func (d *Database) CreateUser(id, email, name, avatarURL string) error {
	_, err := d.DB.Exec(
		"INSERT INTO users (id, email, name, avatar_url) VALUES (?, ?, ?, ?)",
		id, email, name, avatarURL,
	)
	return err
}

func (d *Database) GetUser(id string) (*User, error) {
	var u User
	err := d.DB.QueryRow(
		"SELECT id, email, name, avatar_url FROM users WHERE id = ?", id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.AvatarURL)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (d *Database) GetUserByEmail(email string) (*User, error) {
	var u User
	err := d.DB.QueryRow(
		"SELECT id, email, name, avatar_url FROM users WHERE email = ?", email,
	).Scan(&u.ID, &u.Email, &u.Name, &u.AvatarURL)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (d *Database) UpsertOAuthAccount(userID, provider, providerID string) error {
	_, err := d.DB.Exec(
		"INSERT OR IGNORE INTO oauth_accounts (user_id, provider, provider_id) VALUES (?, ?, ?)",
		userID, provider, providerID,
	)
	return err
}

func (d *Database) GetUserByOAuth(provider, providerID string) (*User, error) {
	var u User
	err := d.DB.QueryRow(`
		SELECT u.id, u.email, u.name, u.avatar_url
		FROM users u
		JOIN oauth_accounts oa ON u.id = oa.user_id
		WHERE oa.provider = ? AND oa.provider_id = ?
	`, provider, providerID).Scan(&u.ID, &u.Email, &u.Name, &u.AvatarURL)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
