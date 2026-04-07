package ws

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"slice-consulting/internal/store"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type Client struct {
	ID   string
	Conn *websocket.Conn
	Room *Room
	send chan []byte
}

type Room struct {
	path    string
	clients map[*Client]bool
	mu      sync.RWMutex
}

func (room *Room) Broadcast(sender *Client, msg []byte) {
	room.mu.RLock()
	defer room.mu.RUnlock()

	for client := range room.clients {
		if client != sender {
			select {
			case client.send <- msg:
			default:
			}
		}
	}
}

func (room *Room) AddClient(c *Client) {
	room.mu.Lock()
	defer room.mu.Unlock()
	room.clients[c] = true
}

func (room *Room) RemoveClient(c *Client) {
	room.mu.Lock()
	defer room.mu.Unlock()
	delete(room.clients, c)
}

func (room *Room) ClientCount() int {
	room.mu.RLock()
	defer room.mu.RUnlock()
	return len(room.clients)
}

type Relay struct {
	rooms    map[string]*Room
	mu       sync.RWMutex
	sessions *store.SessionTracker
}

func NewRelay(sessions *store.SessionTracker) *Relay {
	return &Relay{
		rooms:    make(map[string]*Room),
		sessions: sessions,
	}
}

func (relay *Relay) GetOrCreateRoom(filePath string) *Room {
	relay.mu.Lock()
	defer relay.mu.Unlock()

	if room, ok := relay.rooms[filePath]; ok {
		return room
	}

	room := &Room{
		path:    filePath,
		clients: make(map[*Client]bool),
	}
	relay.rooms[filePath] = room
	return room
}

func (relay *Relay) RemoveRoom(filePath string) {
	relay.mu.Lock()
	defer relay.mu.Unlock()
	delete(relay.rooms, filePath)
}

func (relay *Relay) RoomCount() int {
	relay.mu.RLock()
	defer relay.mu.RUnlock()
	return len(relay.rooms)
}

func (relay *Relay) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("doc")
	clientID := r.URL.Query().Get("client")
	if filePath == "" || clientID == "" {
		http.Error(w, "doc and client query params required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	room := relay.GetOrCreateRoom(filePath)
	client := &Client{
		ID:   clientID,
		Conn: conn,
		Room: room,
		send: make(chan []byte, 256),
	}

	room.AddClient(client)
	relay.sessions.Add(filePath, clientID)

	go client.writePump()
	go client.readPump(relay)
}

func (c *Client) readPump(relay *Relay) {
	defer func() {
		c.Room.RemoveClient(c)
		relay.sessions.Remove(c.Room.path, c.ID)

		if c.Room.ClientCount() == 0 {
			relay.RemoveRoom(c.Room.path)
		}

		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		relay.sessions.Heartbeat(c.Room.path, c.ID)
		c.Room.Broadcast(c, message)
	}
}

func (c *Client) writePump() {
	defer c.Conn.Close()

	for msg := range c.send {
		err := c.Conn.WriteMessage(websocket.BinaryMessage, msg)
		if err != nil {
			break
		}
	}
}
