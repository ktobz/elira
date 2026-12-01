package integration

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type wsEvent struct {
	Type    string `json:"type"`
	Message struct {
		ID          string `json:"id"`
		Seq         int64  `json:"seq"`
		ClientMsgID string `json:"client_msg_id"`
	} `json:"message"`
}

func (e *env) dial(token string) *websocket.Conn {
	e.t.Helper()
	url := strings.Replace(e.Srv.URL, "http://", "ws://", 1) + "/v1/ws?token=" + token
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		e.t.Fatalf("dial websocket: %v", err)
	}
	return conn
}

func (e *env) sendText(a account, convID, clientID, body string) (string, int64) {
	e.t.Helper()
	r := e.post("/v1/conversations/"+convID+"/messages", map[string]any{
		"client_msg_id": clientID,
		"body":          body,
	}, a.Access, a.Device)
	e.mustStatus(r, http.StatusCreated, "send "+clientID)
	msg := r.Body["message"].(map[string]any)
	return mustString(msg, "id"), int64(mustFloat(msg, "seq"))
}

func readEvents(conn *websocket.Conn, max int) []wsEvent {
	var out []wsEvent
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for i := 0; i < max; i++ {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var ev wsEvent
		if json.Unmarshal(raw, &ev) == nil {
			out = append(out, ev)
		}
	}
	return out
}

// TestReconnectNoLossNoDuplication kills the recipient's socket repeatedly under
// load, then proves /v1/messages/sync returns every message exactly once.
func TestReconnectNoLossNoDuplication(t *testing.T) {
	e := newEnv(t)
	amara := e.register("ws-amara@example.com")
	marceau := e.register("ws-marceau@example.com")
	convID := e.mutualMatch(amara, marceau)

	// Idempotent duplicate send: same client_msg_id returns the same row.
	id1, seq1 := e.sendText(amara, convID, "dup-msg-000001", "first delivery")
	id2, seq2 := e.sendText(amara, convID, "dup-msg-000001", "first delivery")
	if id1 != id2 || seq1 != seq2 {
		t.Fatalf("duplicate client_msg_id created a second message: %s/%d vs %s/%d", id1, seq1, id2, seq2)
	}

	// Six connect/send/kill cycles. Each cycle delivers at most one live event,
	// then the socket is torn down mid-stream.
	const cycles = 6
	const perCycle = 3
	for c := 0; c < cycles; c++ {
		conn := e.dial(marceau.Access)
		time.Sleep(60 * time.Millisecond)
		for i := 0; i < perCycle; i++ {
			e.sendText(amara, convID, fmtClientID(c, i), "message body")
		}
		readEvents(conn, 1)
		_ = conn.Close()
		time.Sleep(30 * time.Millisecond)
	}

	total := 1 + cycles*perCycle
	sync := e.get("/v1/messages/sync?conversation_id="+convID+"&after_seq=0", marceau.Access)
	e.mustStatus(sync, http.StatusOK, "sync all")
	msgs := mustSlice(sync.Body, "messages")
	if len(msgs) != total {
		t.Fatalf("message loss: want %d, got %d", total, len(msgs))
	}
	seenSeq := map[int64]bool{}
	seenClient := map[string]bool{}
	for _, raw := range msgs {
		m := raw.(map[string]any)
		seq := int64(mustFloat(m, "seq"))
		if seenSeq[seq] {
			t.Fatalf("duplicate seq %d", seq)
		}
		seenSeq[seq] = true
		client := mustString(m, "client_msg_id")
		if seenClient[client] {
			t.Fatalf("duplicate client_msg_id %s", client)
		}
		seenClient[client] = true
	}
	for i := int64(1); i <= int64(total); i++ {
		if !seenSeq[i] {
			t.Fatalf("gap in sequence: missing %d", i)
		}
	}

	// Nothing new after the last known sequence.
	empty := e.get("/v1/messages/sync?conversation_id="+convID+"&after_seq="+itoa(int64(total)), amara.Access)
	e.mustStatus(empty, http.StatusOK, "sync empty")
	if len(mustSlice(empty.Body, "messages")) != 0 {
		t.Fatal("expected no messages after the latest seq")
	}

	// Live delivery still works after repeated reconnects.
	conn := e.dial(marceau.Access)
	time.Sleep(60 * time.Millisecond)
	sentID, sentSeq := e.sendText(amara, convID, "live-msg-000001", "live after reconnect")
	events := readEvents(conn, 1)
	_ = conn.Close()
	if len(events) != 1 || events[0].Message.ID != sentID || events[0].Message.Seq != sentSeq {
		t.Fatalf("live delivery broken after reconnect: %+v", events)
	}

	tail := e.get("/v1/messages/sync?conversation_id="+convID+"&after_seq="+itoa(int64(total)), marceau.Access)
	e.mustStatus(tail, http.StatusOK, "tail sync")
	if len(mustSlice(tail.Body, "messages")) != 1 {
		t.Fatalf("expected exactly one tail message, got %s", string(tail.Raw))
	}
}

func fmtClientID(cycle, i int) string {
	return "cycle-" + itoa(int64(cycle)) + "-msg-" + itoa(int64(i))
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	digits := make([]byte, 0, 12)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}
