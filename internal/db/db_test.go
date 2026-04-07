package db

import (
	"os"
	"testing"
)

func TestOpenCreatesTablesAndCloses(t *testing.T) {
	path := t.TempDir() + "/test.db"
	database, err := Open(path)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer database.Close()

	tables := []string{"users", "oauth_accounts", "refresh_tokens", "api_keys", "spaces", "space_members"}
	for _, table := range tables {
		var name string
		err := database.DB.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %s not found: %v", table, err)
		}
	}

	database.Close()
	os.Remove(path)
}

func TestCreateAndGetUser(t *testing.T) {
	database, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	err = database.CreateUser("u1", "test@example.com", "Test User", "https://avatar.url")
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	user, err := database.GetUser("u1")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}
	if user.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", user.Email)
	}
	if user.Name != "Test User" {
		t.Errorf("expected name Test User, got %s", user.Name)
	}
}
