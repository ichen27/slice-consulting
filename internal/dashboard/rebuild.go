package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"slice-consulting/internal/spaces"
)

// Settings is the per-space .dashboard.json payload.
type Settings struct {
	AutoRebuild       bool      `json:"auto_rebuild"`
	LastRebuildAt     time.Time `json:"last_rebuild_at"`
	LastRebuildStatus string    `json:"last_rebuild_status"` // ok|partial|error|""
	LastRebuildError  string    `json:"last_rebuild_error,omitempty"`
	TokensUsed        int       `json:"tokens_used,omitempty"`
}

// Engine owns the per-space rebuild mutex and schedules debounced rebuilds.
type Engine struct {
	DataDir string
	LLM     LLMClient

	mu    sync.Mutex
	locks map[string]*spaceLock
}

type spaceLock struct {
	mu       sync.Mutex
	pending  bool
	debounce *time.Timer
}

func NewEngine(dataDir string, llm LLMClient) *Engine {
	return &Engine{DataDir: dataDir, LLM: llm, locks: map[string]*spaceLock{}}
}

func (e *Engine) lockFor(spaceID string) *spaceLock {
	e.mu.Lock()
	defer e.mu.Unlock()
	if l, ok := e.locks[spaceID]; ok {
		return l
	}
	l := &spaceLock{}
	e.locks[spaceID] = l
	return l
}

// Rebuild runs a full rebuild synchronously. Safe to call concurrently with
// itself per space — the per-space mutex serialises. Caller supplies ctx.
func (e *Engine) Rebuild(ctx context.Context, spaceID string) error {
	l := e.lockFor(spaceID)
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := spaces.EnsureDirs(e.DataDir, spaceID); err != nil {
		return err
	}

	notes, err := readAllNotes(filepath.Join(e.DataDir, spaces.NotesRoot(spaceID)))
	if err != nil {
		e.writeStatus(spaceID, "error", err.Error(), 0)
		return err
	}

	set, err := e.LLM.RebuildIndexes(ctx, notes)
	if err != nil {
		e.writeStatus(spaceID, "error", err.Error(), 0)
		return err
	}

	files := []struct {
		kind    string
		content string
	}{
		{"clients", set.Clients},
		{"consultants", set.Consultants},
		{"calendar", set.Calendar},
		{"work-logs", set.WorkLogs},
	}
	for _, f := range files {
		if err := atomicWrite(filepath.Join(e.DataDir, spaces.IndexPath(spaceID, f.kind)), []byte(f.content)); err != nil {
			e.writeStatus(spaceID, "error", err.Error(), set.TokensUsed)
			return err
		}
	}
	e.writeStatus(spaceID, "ok", "", set.TokensUsed)
	return nil
}

// ScheduleDebounced enqueues a rebuild after `delay` of idle. Extra calls
// within the window reset the timer. Used for auto-rebuild on note save.
func (e *Engine) ScheduleDebounced(spaceID string, delay time.Duration) {
	l := e.lockFor(spaceID)
	e.mu.Lock()
	if l.debounce != nil {
		l.debounce.Stop()
	}
	l.debounce = time.AfterFunc(delay, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		if err := e.Rebuild(ctx, spaceID); err != nil {
			log.Printf("debounced rebuild for %s failed: %v", spaceID, err)
		}
	})
	e.mu.Unlock()
}

// LoadSettings reads .dashboard.json for a space, returning a zero value
// (not an error) when the file does not exist yet.
func (e *Engine) LoadSettings(spaceID string) (Settings, error) {
	path := filepath.Join(e.DataDir, spaces.DashboardSettingsPath(spaceID))
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Settings{AutoRebuild: true}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

func (e *Engine) writeStatus(spaceID, status, errMsg string, tokens int) {
	s, _ := e.LoadSettings(spaceID)
	s.LastRebuildAt = time.Now().UTC()
	s.LastRebuildStatus = status
	s.LastRebuildError = errMsg
	if tokens > 0 {
		s.TokensUsed = tokens
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	path := filepath.Join(e.DataDir, spaces.DashboardSettingsPath(spaceID))
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	_ = os.WriteFile(path, data, 0644)
}

func readAllNotes(notesRoot string) ([]Note, error) {
	var notes []Note
	if _, err := os.Stat(notesRoot); os.IsNotExist(err) {
		return notes, nil
	}
	err := filepath.WalkDir(notesRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(notesRoot, path)
		notes = append(notes, Note{Path: filepath.ToSlash(rel), Content: string(data)})
		return nil
	})
	return notes, err
}

// atomicWrite does tempfile + rename.
func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp := path + fmt.Sprintf(".tmp-%d", time.Now().UnixNano())
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
