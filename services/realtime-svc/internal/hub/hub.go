package hub

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
)

// Client represents a single WebSocket connection.
type Client struct {
	ID     string
	UserID string
	Rooms  map[string]bool
	conn   *websocket.Conn
	send   chan []byte
}

// Hub manages all active WebSocket clients and room subscriptions.
type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Client          // clientID → Client
	rooms   map[string]map[string]*Client // room → clientID → Client
	logger  zerolog.Logger
}

// New creates a new Hub.
func New(logger zerolog.Logger) *Hub {
	return &Hub{
		clients: make(map[string]*Client),
		rooms:   make(map[string]map[string]*Client),
		logger:  logger,
	}
}

// Register adds a WebSocket connection to the hub.
func (h *Hub) Register(userID string, conn *websocket.Conn, rooms []string) *Client {
	client := &Client{
		ID:     uuid.New().String(),
		UserID: userID,
		Rooms:  make(map[string]bool),
		conn:   conn,
		send:   make(chan []byte, 256),
	}

	h.mu.Lock()
	h.clients[client.ID] = client
	for _, room := range rooms {
		if _, ok := h.rooms[room]; !ok {
			h.rooms[room] = make(map[string]*Client)
		}
		h.rooms[room][client.ID] = client
		client.Rooms[room] = true
	}
	h.mu.Unlock()

	h.logger.Info().Str("client", client.ID).Str("user", userID).Strs("rooms", rooms).Msg("ws client registered")
	go client.writePump(h)
	return client
}

// Unregister removes a client from the hub and all its rooms.
func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[client.ID]; !ok {
		return
	}
	delete(h.clients, client.ID)
	for room := range client.Rooms {
		delete(h.rooms[room], client.ID)
		if len(h.rooms[room]) == 0 {
			delete(h.rooms, room)
		}
	}
	close(client.send)
	h.logger.Info().Str("client", client.ID).Msg("ws client unregistered")
}

// Broadcast sends a message to all clients in the given room.
func (h *Hub) Broadcast(room string, msg []byte) int {
	h.mu.RLock()
	members, ok := h.rooms[room]
	if !ok {
		h.mu.RUnlock()
		return 0
	}
	// copy to avoid holding lock during send
	targets := make([]*Client, 0, len(members))
	for _, c := range members {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	sent := 0
	for _, c := range targets {
		select {
		case c.send <- msg:
			sent++
		default:
			// Slow client — drop and unregister
			go h.Unregister(c)
		}
	}
	return sent
}

// BroadcastAll sends to every connected client.
func (h *Hub) BroadcastAll(msg []byte) int {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.clients))
	for _, c := range h.clients {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	sent := 0
	for _, c := range targets {
		select {
		case c.send <- msg:
			sent++
		default:
			go h.Unregister(c)
		}
	}
	return sent
}

// ConnectedCount returns the number of connected clients.
func (h *Hub) ConnectedCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ReadPump reads incoming messages from the WebSocket connection.
// Each client runs this in a goroutine; when it exits, the client is unregistered.
func (h *Hub) ReadPump(client *Client) {
	defer h.Unregister(client)
	client.conn.SetReadLimit(4096)
	client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, msg, err := client.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				h.logger.Debug().Err(err).Msg("ws unexpected close")
			}
			break
		}
		// Handle client → server messages (subscribe to new rooms, etc.)
		h.handleClientMessage(client, msg)
	}
}

func (h *Hub) handleClientMessage(client *Client, raw []byte) {
	var msg struct {
		Action string   `json:"action"`
		Rooms  []string `json:"rooms"`
	}
	if err := json.Unmarshal(raw, &msg); err != nil {
		return
	}
	switch msg.Action {
	case "subscribe":
		h.mu.Lock()
		for _, room := range msg.Rooms {
			if _, ok := h.rooms[room]; !ok {
				h.rooms[room] = make(map[string]*Client)
			}
			h.rooms[room][client.ID] = client
			client.Rooms[room] = true
		}
		h.mu.Unlock()
	case "unsubscribe":
		h.mu.Lock()
		for _, room := range msg.Rooms {
			delete(h.rooms[room], client.ID)
			delete(client.Rooms, room)
		}
		h.mu.Unlock()
	case "ping":
		ack, _ := json.Marshal(map[string]string{"action": "pong"})
		select {
		case client.send <- ack:
		default:
		}
	}
}

// writePump drains the send channel to the WebSocket connection.
func (c *Client) writePump(h *Hub) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(msg)
			// Flush any queued messages
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-c.send)
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
