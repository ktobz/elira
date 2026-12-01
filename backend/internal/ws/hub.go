package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"elira/internal/platform/presence"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 25 * time.Second
	maxMessageSize = 4096
	sendBuffer     = 64
)

type Event struct {
	Type           string    `json:"type"`
	ConversationID uuid.UUID `json:"conversation_id,omitempty"`
	Message        any       `json:"message,omitempty"`
}

// Hub tracks live sockets. Delivery is best-effort: durability lives in the
// database, and clients reconcile gaps through /v1/messages/sync on reconnect.
type Hub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID]map[*client]struct{}
	pres    presence.Store
	nodeID  string
	bus     Bus
}

type fanoutEnvelope struct {
	Origin string          `json:"origin"`
	Users  []uuid.UUID     `json:"users"`
	Event  json.RawMessage `json:"event"`
}

type client struct {
	hub    *Hub
	userID uuid.UUID
	conn   *websocket.Conn
	send   chan []byte
}

func NewHub(pres presence.Store) *Hub {
	return &Hub{
		clients: make(map[uuid.UUID]map[*client]struct{}),
		pres:    pres,
		nodeID:  uuid.NewString(),
	}
}

// EnableFanout wires the hub to a shared bus so other nodes receive live
// events. Local delivery still happens immediately; the bus is additive.
func (h *Hub) EnableFanout(bus Bus) { h.bus = bus }

// Start subscribes to the shared bus until ctx is cancelled.
func (h *Hub) Start(ctx context.Context) {
	if h.bus == nil {
		return
	}
	go func() {
		if err := h.bus.Subscribe(ctx, h.onBusEvent); err != nil && ctx.Err() == nil {
			slog.Error("ws: fanout subscription ended", "err", err)
		}
	}()
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(*http.Request) bool { return true },
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &client{hub: h, userID: userID, conn: conn, send: make(chan []byte, sendBuffer)}
	h.register(c)
	_ = h.pres.SetOnline(r.Context(), userID, 90*time.Second)

	go c.writePump()
	go c.readPump(r.Context())
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.userID] == nil {
		h.clients[c.userID] = make(map[*client]struct{})
	}
	h.clients[c.userID][c] = struct{}{}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	remaining := 0
	if set, ok := h.clients[c.userID]; ok {
		delete(set, c)
		remaining = len(set)
		if remaining == 0 {
			delete(h.clients, c.userID)
		}
	}
	h.mu.Unlock()
	close(c.send)
	_ = c.conn.Close()
	if remaining == 0 {
		_ = h.pres.SetOffline(context.Background(), c.userID)
	}
}

// Publish delivers locally and, when fan-out is enabled, to every other node.
// The origin node ignores its own bus echo to avoid double delivery. Clients
// still reconcile gaps through /v1/messages/sync.
func (h *Hub) Publish(userIDs []uuid.UUID, ev Event) {
	raw, err := json.Marshal(ev)
	if err != nil {
		return
	}
	h.deliver(userIDs, raw)
	if h.bus == nil || len(userIDs) == 0 {
		return
	}
	envelope, err := json.Marshal(fanoutEnvelope{Origin: h.nodeID, Users: userIDs, Event: raw})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := h.bus.Publish(ctx, envelope); err != nil {
		slog.Warn("ws: fanout publish failed", "err", err, "type", ev.Type)
	}
}

func (h *Hub) deliver(userIDs []uuid.UUID, raw []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range userIDs {
		for c := range h.clients[id] {
			select {
			case c.send <- raw:
			default:
				// Slow consumer: drop. The client will recover via sync.
				slog.Warn("ws: dropping event for slow consumer", "user_id", id)
			}
		}
	}
}

func (h *Hub) onBusEvent(payload []byte) {
	var envelope fanoutEnvelope
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return
	}
	if envelope.Origin == h.nodeID || len(envelope.Users) == 0 {
		return
	}
	h.deliver(envelope.Users, envelope.Event)
}

func (h *Hub) Connections() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	n := 0
	for _, set := range h.clients {
		n += len(set)
	}
	return n
}

func (c *client) readPump(ctx context.Context) {
	defer c.hub.unregister(c)
	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		_ = c.hub.pres.SetOnline(ctx, c.userID, 90*time.Second)
		return nil
	})
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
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
