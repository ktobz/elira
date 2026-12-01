package ws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"elira/internal/platform/presence"
)

// testBus is an in-memory pub/sub that behaves like Redis: every subscriber
// (including the publisher's own node) receives the envelope.
type testBus struct {
	mu   sync.Mutex
	next int
	subs map[int]chan []byte
}

func newTestBus() *testBus { return &testBus{subs: make(map[int]chan []byte)} }

func (b *testBus) Publish(_ context.Context, payload []byte) error {
	b.mu.Lock()
	channels := make([]chan []byte, 0, len(b.subs))
	for _, ch := range b.subs {
		channels = append(channels, ch)
	}
	b.mu.Unlock()
	for _, ch := range channels {
		select {
		case ch <- payload:
		default:
		}
	}
	return nil
}

func (b *testBus) Subscribe(ctx context.Context, handler func([]byte)) error {
	ch := make(chan []byte, 32)
	b.mu.Lock()
	id := b.next
	b.next++
	b.subs[id] = ch
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.subs, id)
		b.mu.Unlock()
	}()
	for {
		select {
		case <-ctx.Done():
			return nil
		case payload := <-ch:
			handler(payload)
		}
	}
}

type received struct {
	Type           string    `json:"type"`
	ConversationID uuid.UUID `json:"conversation_id"`
	Message        struct {
		ID  string `json:"id"`
		Seq int    `json:"seq"`
	} `json:"message"`
}

func TestFanoutAcrossNodesWithoutDuplicates(t *testing.T) {
	hubA := NewHub(presence.NewMemory())
	hubB := NewHub(presence.NewMemory())
	bus := newTestBus()
	hubA.EnableFanout(bus)
	hubB.EnableFanout(bus)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hubA.Start(ctx)
	hubB.Start(ctx)

	userID := uuid.New()
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hubA.ServeWS(w, r, userID)
	}))
	defer srvA.Close()
	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hubB.ServeWS(w, r, userID)
	}))
	defer srvB.Close()

	dial := func(srv *httptest.Server) *websocket.Conn {
		url := "ws" + strings.TrimPrefix(srv.URL, "http")
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		return conn
	}
	connA := dial(srvA)
	defer connA.Close()
	connB := dial(srvB)
	defer connB.Close()

	// Let both subscribers and socket registrations settle.
	time.Sleep(250 * time.Millisecond)

	conversationID := uuid.New()
	event := Event{
		Type:           "message.created",
		ConversationID: conversationID,
		Message:        map[string]any{"id": "msg-1", "seq": 1, "body": "hello across nodes"},
	}
	hubA.Publish([]uuid.UUID{userID}, event)

	read := func(conn *websocket.Conn, label string) received {
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var msg received
		if err := conn.ReadJSON(&msg); err != nil {
			t.Fatalf("%s read: %v", label, err)
		}
		return msg
	}

	local := read(connA, "origin node")
	if local.Type != "message.created" || local.ConversationID != conversationID {
		t.Fatalf("origin delivery wrong: %+v", local)
	}

	remote := read(connB, "remote node")
	if remote.Type != "message.created" || remote.ConversationID != conversationID || remote.Message.ID != "msg-1" {
		t.Fatalf("remote delivery wrong: %+v", remote)
	}

	// The origin node must ignore its own bus echo: no second frame.
	_ = connA.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
	if _, raw, err := connA.ReadMessage(); err == nil {
		t.Fatalf("origin received a duplicate frame: %s", string(raw))
	}
}
