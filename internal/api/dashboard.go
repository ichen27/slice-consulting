package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"slice-consulting/internal/auth"
	"slice-consulting/internal/dashboard"
	"slice-consulting/internal/db"
	"slice-consulting/internal/indexmd"
	"slice-consulting/internal/spaces"
)

// DashboardHandler serves the /api/spaces and /api/spaces/:id/* routes that
// back the dashboard UI.
type DashboardHandler struct {
	DB      *db.Database
	Engine  *dashboard.Engine
	DataDir string
}

func NewDashboardHandler(database *db.Database, engine *dashboard.Engine, dataDir string) *DashboardHandler {
	return &DashboardHandler{DB: database, Engine: engine, DataDir: dataDir}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// requireMember returns the authenticated user id, 401s if unauthenticated,
// or 403s if the user is not a member of the space. Returns ok=false when
// the caller has already been written to.
func (h *DashboardHandler) requireMember(w http.ResponseWriter, r *http.Request, spaceID string) (userID string, ok bool) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return "", false
	}
	member, err := h.DB.IsSpaceMember(spaceID, claims.UserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return "", false
	}
	if !member {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "not a member of space"})
		return "", false
	}
	return claims.UserID, true
}

// GET /api/spaces — list spaces the caller belongs to.
func (h *DashboardHandler) ListSpaces(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	// Ensure the caller has a personal space before listing.
	if _, err := h.DB.EnsurePersonalSpace(claims.UserID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := spaces.EnsureDirs(h.DataDir, db.PersonalSpaceID(claims.UserID)); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	list, err := h.DB.ListUserSpaces(claims.UserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// POST /api/spaces — create a shared space.
func (h *DashboardHandler) CreateSpace(w http.ResponseWriter, r *http.Request) {
	claims := auth.GetClaims(r.Context())
	if claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var req struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name required"})
		return
	}
	if req.Slug == "" {
		req.Slug = strings.Trim(slugify(req.Name), "-")
		if req.Slug == "" {
			req.Slug = "space-" + generateID()
		}
	}
	if !validSpaceSlug(req.Slug) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "slug must be 1–64 lowercase letters, numbers or internal hyphens"})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	id := req.Slug
	_, err := h.DB.DB.Exec(
		`INSERT INTO spaces (id, slug, name, created_by, kind) VALUES (?, ?, ?, ?, 'shared')`,
		id, req.Slug, req.Name, claims.UserID,
	)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "space exists or invalid"})
		return
	}
	if _, err := h.DB.DB.Exec(
		`INSERT INTO space_members (space_id, user_id, role) VALUES (?, ?, 'owner')`,
		id, claims.UserID,
	); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := spaces.EnsureDirs(h.DataDir, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "slug": req.Slug, "name": req.Name, "kind": "shared"})
}

// GET /api/spaces/:id — space metadata + last rebuild status.
func (h *DashboardHandler) GetSpace(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	userID, ok := h.requireMember(w, r, spaceID)
	if !ok {
		return
	}
	space, err := h.DB.GetSpace(spaceID, userID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	settings, _ := h.Engine.LoadSettings(spaceID)
	writeJSON(w, http.StatusOK, map[string]any{
		"space":    space,
		"settings": settings,
	})
}

// GET /api/spaces/:id/index/:kind — parsed JSON for one index kind.
func (h *DashboardHandler) GetIndex(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	kind := chi.URLParam(r, "kind")
	if !indexmd.KnownKind(kind) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown kind"})
		return
	}
	if _, ok := h.requireMember(w, r, spaceID); !ok {
		return
	}
	path := filepath.Join(h.DataDir, spaces.IndexPath(spaceID, kind))
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		writeJSON(w, http.StatusOK, indexmd.ParseResult{Kind: indexmd.Kind(kind), Entities: []indexmd.Entity{}, Warnings: []indexmd.Warning{}})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	res, err := indexmd.Parse(indexmd.Kind(kind), string(data))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// POST /api/spaces/:id/rebuild — run a synchronous rebuild.
func (h *DashboardHandler) Rebuild(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	if _, ok := h.requireMember(w, r, spaceID); !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	if err := h.Engine.Rebuild(ctx, spaceID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	settings, _ := h.Engine.LoadSettings(spaceID)
	writeJSON(w, http.StatusOK, settings)
}

// GET /api/spaces/:id/stats — note count + last activity + quick totals.
func (h *DashboardHandler) Stats(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	if _, ok := h.requireMember(w, r, spaceID); !ok {
		return
	}
	notesRoot := filepath.Join(h.DataDir, spaces.NotesRoot(spaceID))
	noteCount, lastMod, _ := countNotes(notesRoot)
	counts := map[string]int{}
	for _, kind := range []string{"clients", "consultants", "calendar", "work-logs"} {
		p := filepath.Join(h.DataDir, spaces.IndexPath(spaceID, kind))
		if data, err := os.ReadFile(p); err == nil {
			if res, err := indexmd.Parse(indexmd.Kind(kind), string(data)); err == nil {
				counts[kind] = len(res.Entities)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"note_count":      noteCount,
		"last_note_saved": lastMod,
		"entity_counts":   counts,
	})
}

func countNotes(root string) (int, time.Time, error) {
	var count int
	var lastMod time.Time
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		count++
		if info, err := d.Info(); err == nil && info.ModTime().After(lastMod) {
			lastMod = info.ModTime()
		}
		return nil
	})
	if os.IsNotExist(err) {
		return 0, time.Time{}, nil
	}
	return count, lastMod, err
}

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ', r == '-', r == '_':
			b.WriteRune('-')
		}
	}
	return b.String()
}

// Space IDs become filesystem components and must be validated before any insert.
func validSpaceSlug(slug string) bool {
	if len(slug) == 0 || len(slug) > 64 || strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return false
	}
	for _, r := range slug {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}
