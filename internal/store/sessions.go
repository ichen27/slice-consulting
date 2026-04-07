package store

import (
	"sync"
	"time"
)

type clientSession struct {
	clientID string
	joinedAt time.Time
	lastPing time.Time
}

type SessionTracker struct {
	mu       sync.RWMutex
	sessions map[string][]clientSession // filePath -> clients
	timeout  time.Duration
}

func NewSessionTracker(heartbeatTimeout time.Duration) *SessionTracker {
	return &SessionTracker{
		sessions: make(map[string][]clientSession),
		timeout:  heartbeatTimeout,
	}
}

func (s *SessionTracker) Add(filePath, clientID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.sessions[filePath] = append(s.sessions[filePath], clientSession{
		clientID: clientID,
		joinedAt: now,
		lastPing: now,
	})
}

func (s *SessionTracker) Remove(filePath, clientID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	clients := s.sessions[filePath]
	for i, c := range clients {
		if c.clientID == clientID {
			s.sessions[filePath] = append(clients[:i], clients[i+1:]...)
			break
		}
	}
	if len(s.sessions[filePath]) == 0 {
		delete(s.sessions, filePath)
	}
}

func (s *SessionTracker) HasActiveSession(filePath string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions[filePath]) > 0
}

func (s *SessionTracker) GetClients(filePath string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var ids []string
	for _, c := range s.sessions[filePath] {
		ids = append(ids, c.clientID)
	}
	return ids
}

func (s *SessionTracker) GetDesignatedSaver(filePath string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	clients := s.sessions[filePath]
	if len(clients) == 0 {
		return ""
	}

	oldest := clients[0]
	for _, c := range clients[1:] {
		if c.joinedAt.Before(oldest.joinedAt) {
			oldest = c
		}
	}
	return oldest.clientID
}

func (s *SessionTracker) Heartbeat(filePath, clientID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, c := range s.sessions[filePath] {
		if c.clientID == clientID {
			s.sessions[filePath][i].lastPing = time.Now()
			return
		}
	}
}

func (s *SessionTracker) CleanupStale() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	var cleanedFiles []string

	for filePath, clients := range s.sessions {
		var alive []clientSession
		for _, c := range clients {
			if now.Sub(c.lastPing) < s.timeout {
				alive = append(alive, c)
			}
		}
		if len(alive) == 0 {
			delete(s.sessions, filePath)
			cleanedFiles = append(cleanedFiles, filePath)
		} else {
			s.sessions[filePath] = alive
		}
	}
	return cleanedFiles
}
