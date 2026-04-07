package ws

import (
	"testing"
	"time"

	"slice-consulting/internal/store"
)

func TestRoomLifecycle(t *testing.T) {
	sessions := store.NewSessionTracker(30 * time.Second)
	relay := NewRelay(sessions)

	room := relay.GetOrCreateRoom("doc.md")
	if room == nil {
		t.Fatal("GetOrCreateRoom returned nil")
	}

	room2 := relay.GetOrCreateRoom("doc.md")
	if room != room2 {
		t.Error("expected same room instance")
	}

	room3 := relay.GetOrCreateRoom("other.md")
	if room == room3 {
		t.Error("expected different room instance")
	}

	if relay.RoomCount() != 2 {
		t.Errorf("expected 2 rooms, got %d", relay.RoomCount())
	}
}
