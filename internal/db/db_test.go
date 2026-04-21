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

func TestEnsurePersonalSpaceIsIdempotent(t *testing.T) {
	database, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := database.CreateUser("u1", "a@b.c", "A", ""); err != nil {
		t.Fatal(err)
	}

	id1, err := database.EnsurePersonalSpace("u1")
	if err != nil {
		t.Fatalf("EnsurePersonalSpace: %v", err)
	}
	if id1 != PersonalSpaceID("u1") {
		t.Fatalf("unexpected id %q", id1)
	}

	id2, err := database.EnsurePersonalSpace("u1")
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if id2 != id1 {
		t.Fatalf("ids differ across calls: %q vs %q", id1, id2)
	}

	var count int
	if err := database.DB.QueryRow(`SELECT COUNT(*) FROM spaces WHERE id = ?`, id1).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one row, got %d", count)
	}

	s, err := database.GetSpace(id1, "u1")
	if err != nil {
		t.Fatalf("GetSpace: %v", err)
	}
	if s.Kind != "personal" {
		t.Errorf("kind = %q, want personal", s.Kind)
	}
	if s.Role != "owner" {
		t.Errorf("role = %q, want owner", s.Role)
	}
}

func TestIsSpaceMember(t *testing.T) {
	database, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	database.CreateUser("u1", "a@b.c", "A", "")
	database.CreateUser("u2", "b@b.c", "B", "")
	id, err := database.EnsurePersonalSpace("u1")
	if err != nil {
		t.Fatal(err)
	}

	ok, err := database.IsSpaceMember(id, "u1")
	if err != nil || !ok {
		t.Errorf("u1 should be member of own space (ok=%v, err=%v)", ok, err)
	}
	ok, err = database.IsSpaceMember(id, "u2")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Errorf("u2 should not be member of u1's space")
	}
}

func TestListUserSpacesPersonalFirst(t *testing.T) {
	database, err := Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	database.CreateUser("u1", "a@b.c", "A", "")
	personal, _ := database.EnsurePersonalSpace("u1")

	// Hand-create a shared space and add u1 as member.
	_, err = database.DB.Exec(
		`INSERT INTO spaces (id, slug, name, created_by, kind) VALUES (?, ?, ?, ?, 'shared')`,
		"s1", "acme", "Acme", "u1",
	)
	if err != nil {
		t.Fatal(err)
	}
	database.DB.Exec(`INSERT INTO space_members (space_id, user_id, role) VALUES (?, ?, 'owner')`, "s1", "u1")

	spaces, err := database.ListUserSpaces("u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(spaces) != 2 {
		t.Fatalf("expected 2 spaces, got %d", len(spaces))
	}
	if spaces[0].ID != personal {
		t.Errorf("expected personal space first, got %q", spaces[0].ID)
	}
	if spaces[1].ID != "s1" {
		t.Errorf("expected shared second, got %q", spaces[1].ID)
	}
}
