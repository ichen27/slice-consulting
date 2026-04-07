package db

import (
	"database/sql"
	"fmt"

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
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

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
	`
	_, err := db.Exec(schema)
	return err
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
