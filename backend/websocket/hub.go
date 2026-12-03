package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"pulsevote/backend/models"
	"pulsevote/backend/repository"
)

const (
	writeWait         = 10 * time.Second
	pongWait          = 60 * time.Second
	pingPeriod        = 25 * time.Second
	maxMessageSize    = 1024
	maxClientsPerPoll = 500
	maxTotalClients   = 5000
)

var (
	ErrRoomCapacityReached   = errors.New("poll viewer limit reached")
	ErrServerCapacityReached = errors.New("websocket server capacity reached")
)

// OutboundMessage is the JSON envelope pushed to connected WebSocket viewers.
type OutboundMessage struct {
	Type      string `json:"type"`
	Data      any    `json:"data,omitempty"`
	Message   string `json:"message,omitempty"`
	Timestamp string `json:"timestamp"`
}

// InboundMessage represents validated JSON commands accepted from WebSocket clients.
type InboundMessage struct {
	Type    string `json:"type"`
	ShareID string `json:"shareId,omitempty"`
}

// Client represents a single subscribed WebSocket viewer bound to one poll room.
type Client struct {
	hub     *Hub
	conn    *websocket.Conn
	shareID string
	send    chan []byte
}

// Hub manages per-poll WebSocket rooms, Redis Pub/Sub fan-out, and connection limits.
type Hub struct {
	mu           sync.RWMutex
	rooms        map[string]map[*Client]struct{}
	totalClients int
}

// NewHub constructs a WebSocket Hub.
func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]map[*Client]struct{}),
	}
}

// Register adds a client to its authorized poll room, enforcing per-poll and global limits.
func (h *Hub) Register(client *Client) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.totalClients >= maxTotalClients {
		return ErrServerCapacityReached
	}
	room := h.rooms[client.shareID]
	if len(room) >= maxClientsPerPoll {
		return ErrRoomCapacityReached
	}
	if room == nil {
		room = make(map[*Client]struct{})
		h.rooms[client.shareID] = room
	}

	room[client] = struct{}{}
	h.totalClients++
	return nil
}

// Unregister removes a client from its room and closes its outbound channel.
func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	room, exists := h.rooms[client.shareID]
	if !exists {
		return
	}
	if _, ok := room[client]; ok {
		delete(room, client)
		h.totalClients--
		close(client.send)
		if len(room) == 0 {
			delete(h.rooms, client.shareID)
		}
	}
}

// RoomCount returns the number of currently connected viewers for a poll shareID.
func (h *Hub) RoomCount(shareID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[shareID])
}

// BroadcastUpdate fans out a live PollResultsSnapshot to every viewer subscribed to snapshot.ShareID.
func (h *Hub) BroadcastUpdate(snapshot models.PollResultsSnapshot) {
	h.broadcastEnvelope(snapshot.ShareID, OutboundMessage{
		Type:      "poll_update",
		Data:      snapshot,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *Hub) broadcastEnvelope(shareID string, envelope OutboundMessage) {
	payload, err := json.Marshal(envelope)
	if err != nil {
		return
	}

	h.mu.RLock()
	room := h.rooms[shareID]
	targets := make([]*Client, 0, len(room))
	for client := range room {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	for _, client := range targets {
		select {
		case client.send <- payload:
		default:
			// Slow or dead client buffer full; unregister asynchronously.
			go h.Unregister(client)
		}
	}
}

// StartRedisSubscriber listens to Redis Pub/Sub events with automatic reconnection
// and forwards incoming PollResultsSnapshot updates to matching WebSocket rooms.
func (h *Hub) StartRedisSubscriber(ctx context.Context, store repository.RealtimeStore) {
	if store == nil {
		return
	}

	for {
		if ctx.Err() != nil {
			return
		}

		updatesCh, closeSub, err := store.SubscribeResults(ctx)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
				continue
			}
		}

		for {
			select {
			case <-ctx.Done():
				_ = closeSub()
				return
			case snapshot, ok := <-updatesCh:
				if !ok {
					_ = closeSub()
					goto reconnect
				}
				h.BroadcastUpdate(snapshot)
			}
		}

	reconnect:
		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
		}
	}
}

// ServeClient registers the upgraded WebSocket connection, pushes the initial snapshot,
// and starts the concurrent read/write heartbeat pumps.
func (h *Hub) ServeClient(conn *websocket.Conn, shareID string, initialSnapshot models.PollResultsSnapshot) {
	client := &Client{
		hub:     h,
		conn:    conn,
		shareID: shareID,
		send:    make(chan []byte, 32),
	}

	if err := h.Register(client); err != nil {
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseTryAgainLater, err.Error()),
			time.Now().Add(writeWait),
		)
		_ = conn.Close()
		return
	}

	// Send initial results immediately on connect.
	if initialBytes, err := json.Marshal(OutboundMessage{
		Type:      "results_snapshot",
		Data:      initialSnapshot,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}); err == nil {
		client.send <- initialBytes
	}

	go client.writePump()
	client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("websocket read closed unexpectedly: %v", err)
			}
			return
		}

		var msg InboundMessage
		if jsonErr := json.Unmarshal(raw, &msg); jsonErr != nil {
			c.sendError("Invalid WebSocket message format")
			continue
		}

		switch msg.Type {
		case "ping":
			if pongBytes, err := json.Marshal(OutboundMessage{
				Type:      "pong",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
			}); err == nil {
				select {
				case c.send <- pongBytes:
				default:
				}
			}
		case "subscribe":
			// Prevent cross-poll subscription hopping over an existing room socket.
			if msg.ShareID != "" && msg.ShareID != c.shareID {
				c.sendError("Cross-poll subscription is not permitted on this connection")
			}
		default:
			c.sendError("Unsupported message type")
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendError(msg string) {
	payload, err := json.Marshal(OutboundMessage{
		Type:      "error",
		Message:   msg,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return
	}
	select {
	case c.send <- payload:
	default:
	}
}

// NewUpgrader creates a Gorilla WebSocket upgrader enforcing explicit CORS origins.
func NewUpgrader(allowedOrigins []string) websocket.Upgrader {
	allowedSet := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowedSet[origin] = struct{}{}
	}

	return websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			_, ok := allowedSet[origin]
			return ok
		},
	}
}
