package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"slice-consulting/internal/auth"
	"slice-consulting/internal/db"
)

type SpaceHandler struct {
	db *db.Database
}

func NewSpaceHandler(db *db.Database) *SpaceHandler {
	return &SpaceHandler{db: db}
}

func generateID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (h *SpaceHandler) CreateSpace(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}

	id := generateID()
	_, err := h.db.DB.Exec(
		"INSERT INTO spaces (id, slug, name, created_by) VALUES (?, ?, ?, ?)",
		id, req.Slug, req.Name, claims.UserID,
	)
	if err != nil {
		http.Error(w, `{"error":"space already exists or invalid"}`, http.StatusConflict)
		return
	}

	h.db.DB.Exec(
		"INSERT INTO space_members (space_id, user_id, role) VALUES (?, ?, 'owner')",
		id, claims.UserID,
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": id, "slug": req.Slug, "name": req.Name})
}

func (h *SpaceHandler) ListSpaces(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	rows, err := h.db.DB.Query(`
		SELECT s.id, s.slug, s.name, sm.role
		FROM spaces s
		JOIN space_members sm ON s.id = sm.space_id
		WHERE sm.user_id = ?
	`, claims.UserID)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type spaceEntry struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
		Name string `json:"name"`
		Role string `json:"role"`
	}
	var spaces []spaceEntry
	for rows.Next() {
		var s spaceEntry
		rows.Scan(&s.ID, &s.Slug, &s.Name, &s.Role)
		spaces = append(spaces, s)
	}
	if spaces == nil {
		spaces = []spaceEntry{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(spaces)
}
