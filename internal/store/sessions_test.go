package store

import (
	"testing"
	"time"
)

func TestSessionTracker(t *testing.T) {
	tracker := NewSessionTracker(30 * time.Second)

	if tracker.HasActiveSession("doc.md") {
		t.Error("expected no active session")
	}

	tracker.Add("doc.md", "client-1")
	if !tracker.HasActiveSession("doc.md") {
		t.Error("expected active session after Add")
	}

	tracker.Add("doc.md", "client-2")
	clients := tracker.GetClients("doc.md")
	if len(clients) != 2 {
		t.Errorf("expected 2 clients, got %d", len(clients))
	}

	saver := tracker.GetDesignatedSaver("doc.md")
	if saver != "client-1" {
		t.Errorf("expected designated saver client-1, got %s", saver)
	}

	tracker.Remove("doc.md", "client-1")
	saver = tracker.GetDesignatedSaver("doc.md")
	if saver != "client-2" {
		t.Errorf("expected designated saver client-2, got %s", saver)
	}

	tracker.Remove("doc.md", "client-2")
	if tracker.HasActiveSession("doc.md") {
		t.Error("expected no active session after removing all clients")
	}
}

func TestSessionHeartbeat(t *testing.T) {
	tracker := NewSessionTracker(50 * time.Millisecond)

	tracker.Add("doc.md", "client-1")
	if !tracker.HasActiveSession("doc.md") {
		t.Error("expected active session")
	}

	time.Sleep(100 * time.Millisecond)
	tracker.CleanupStale()

	if tracker.HasActiveSession("doc.md") {
		t.Error("expected session to be cleaned up after timeout")
	}
}

func TestSessionHeartbeatRefresh(t *testing.T) {
	tracker := NewSessionTracker(100 * time.Millisecond)

	tracker.Add("doc.md", "client-1")

	time.Sleep(50 * time.Millisecond)
	tracker.Heartbeat("doc.md", "client-1")

	time.Sleep(60 * time.Millisecond)
	tracker.CleanupStale()

	if !tracker.HasActiveSession("doc.md") {
		t.Error("expected session to survive after heartbeat refresh")
	}
}
