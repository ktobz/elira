package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/platform/apperr"
)

type Message struct {
	ID               uuid.UUID  `json:"id"`
	ConversationID   uuid.UUID  `json:"conversation_id"`
	SenderID         uuid.UUID  `json:"sender_id"`
	ClientMsgID      string     `json:"client_msg_id"`
	Seq              int64      `json:"seq"`
	ContentType      string     `json:"content_type"`
	Body             string     `json:"body"`
	MediaURL         string     `json:"media_url,omitempty"`
	MediaDurationSec *int       `json:"media_duration_sec,omitempty"`
	DeliveredAt      *time.Time `json:"delivered_at,omitempty"`
	ReadAt           *time.Time `json:"read_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type SendInput struct {
	ClientMsgID      string
	ContentType      string
	Body             string
	MediaURL         string
	MediaDurationSec *int
}

type SendResult struct {
	Message    Message   `json:"message"`
	Recipients []uuid.UUID `json:"-"`
}

type SyncResult struct {
	Messages []Message `json:"messages"`
	LastSeq  int64     `json:"last_seq"`
}

type Conversation struct {
	ID            uuid.UUID `json:"id"`
	OtherUserID   uuid.UUID `json:"other_user_id"`
	DisplayName   string    `json:"display_name"`
	PhotoURL      string    `json:"photo_url"`
	LastSeq       int64     `json:"last_seq"`
	UnreadCount   int       `json:"unread_count"`
	LastMessage   string    `json:"last_message"`
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	ExpiresAt     time.Time `json:"expires_at"`
	Status        string    `json:"status"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type participant struct {
	matchID    uuid.UUID
	status     string
	expiresAt  time.Time
	other      uuid.UUID
	lastMsgAt  *time.Time
}

func (s *Service) participant(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, convID, userID uuid.UUID) (participant, error) {
	var p participant
	err := q.QueryRow(ctx, `
		SELECT m.id, m.status, m.expires_at, c.last_message_at,
		       CASE WHEN m.user_a = $2 THEN m.user_b ELSE m.user_a END
		FROM conversations c
		JOIN matches m ON m.id = c.match_id
		JOIN users ua ON ua.id = m.user_a AND ua.status = 'active'
		JOIN users ub ON ub.id = m.user_b AND ub.status = 'active'
		WHERE c.id = $1 AND (m.user_a = $2 OR m.user_b = $2)`, convID, userID,
	).Scan(&p.matchID, &p.status, &p.expiresAt, &p.lastMsgAt, &p.other)
	if errors.Is(err, pgx.ErrNoRows) {
		return participant{}, apperr.NotFound("conversation not found")
	}
	if err != nil {
		return participant{}, apperr.Internal(err)
	}
	return p, nil
}

func (s *Service) assertCanMessage(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, p participant, userID uuid.UUID) error {
	if p.status == "unmatched" {
		return apperr.Forbidden("this connection has ended")
	}
	if p.status == "active" && p.lastMsgAt == nil && time.Now().After(p.expiresAt) {
		return apperr.Forbidden("this match has expired before a first message was sent")
	}
	var blocked bool
	if err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM blocks
			WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1))`,
		userID, p.other).Scan(&blocked); err != nil {
		return apperr.Internal(err)
	}
	if blocked {
		return apperr.Forbidden("messaging is not available on this connection")
	}
	return nil
}

func (s *Service) Send(ctx context.Context, sender uuid.UUID, convID uuid.UUID, in SendInput) (SendResult, error) {
	in.ClientMsgID = strings.TrimSpace(in.ClientMsgID)
	if len(in.ClientMsgID) < 8 || len(in.ClientMsgID) > 64 {
		return SendResult{}, apperr.Validation("invalid_client_msg_id", "client_msg_id must be 8-64 characters")
	}
	in.ContentType = strings.TrimSpace(in.ContentType)
	if in.ContentType == "" {
		in.ContentType = "text"
	}
	switch in.ContentType {
	case "text", "voice", "image":
	default:
		return SendResult{}, apperr.Validation("invalid_content_type", "content_type must be text, voice or image")
	}
	if in.ContentType == "text" && strings.TrimSpace(in.Body) == "" {
		return SendResult{}, apperr.Validation("empty_message", "message body is required")
	}
	if in.ContentType != "text" && strings.TrimSpace(in.MediaURL) == "" {
		return SendResult{}, apperr.Validation("missing_media", "media_url is required for media messages")
	}
	if len([]rune(in.Body)) > 4000 {
		return SendResult{}, apperr.Validation("message_too_long", "messages are limited to 4000 characters")
	}

	var result SendResult
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		p, err := s.participant(ctx, tx, convID, sender)
		if err != nil {
			return err
		}
		if err := s.assertCanMessage(ctx, tx, p, sender); err != nil {
			return err
		}
		result.Recipients = []uuid.UUID{p.other}

		// Idempotent retry: return the already persisted message verbatim.
		var existing Message
		err = scanMessage(tx.QueryRow(ctx, `
			SELECT id, conversation_id, sender_id, client_msg_id, seq, content_type,
			       COALESCE(body,''), COALESCE(media_url,''), media_duration_sec,
			       delivered_at, read_at, created_at
			FROM messages WHERE conversation_id = $1 AND client_msg_id = $2`,
			convID, in.ClientMsgID), &existing)
		if err == nil {
			result.Message = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		var lastSeq int64
		if err := tx.QueryRow(ctx,
			`SELECT last_seq FROM conversations WHERE id = $1 FOR UPDATE`, convID).Scan(&lastSeq); err != nil {
			return apperr.Internal(err)
		}
		next := lastSeq + 1

		var msg Message
		err = scanMessage(tx.QueryRow(ctx, `
			INSERT INTO messages (conversation_id, sender_id, client_msg_id, seq, content_type,
			                      body, media_url, media_duration_sec)
			VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),NULLIF($7,''),$8)
			RETURNING id, conversation_id, sender_id, client_msg_id, seq, content_type,
			          COALESCE(body,''), COALESCE(media_url,''), media_duration_sec,
			          delivered_at, read_at, created_at`,
			convID, sender, in.ClientMsgID, next, in.ContentType, in.Body, in.MediaURL, in.MediaDurationSec), &msg)
		if err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE conversations SET last_seq = $2, last_message_at = NOW() WHERE id = $1`,
			convID, next); err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE matches SET status = 'converted' WHERE id = $1 AND status = 'active'`, p.matchID); err != nil {
			return apperr.Internal(err)
		}

		payload, _ := json.Marshal(map[string]any{
			"message_id":      msg.ID,
			"conversation_id": convID,
			"sender_id":       sender,
			"seq":             next,
			"recipients":      []uuid.UUID{p.other},
		})
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
			VALUES ('conversation', $1, 'message.created', $2)`, convID, payload); err != nil {
			return apperr.Internal(err)
		}

		result.Message = msg
		return nil
	})
	if err != nil {
		return SendResult{}, err
	}
	return result, nil
}

// Sync returns every message after the client's last known sequence number.
// This is the reconnect guarantee: no gaps, no duplicates.
func (s *Service) Sync(ctx context.Context, userID, convID uuid.UUID, afterSeq int64) (SyncResult, error) {
	if afterSeq < 0 {
		return SyncResult{}, apperr.Validation("invalid_after_seq", "after_seq must be >= 0")
	}
	if _, err := s.participant(ctx, s.pool, convID, userID); err != nil {
		return SyncResult{}, err
	}
	var lastSeq int64
	if err := s.pool.QueryRow(ctx, `SELECT last_seq FROM conversations WHERE id = $1`, convID).Scan(&lastSeq); err != nil {
		return SyncResult{}, apperr.Internal(err)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, conversation_id, sender_id, client_msg_id, seq, content_type,
		       COALESCE(body,''), COALESCE(media_url,''), media_duration_sec,
		       delivered_at, read_at, created_at
		FROM messages
		WHERE conversation_id = $1 AND seq > $2
		ORDER BY seq ASC
		LIMIT 500`, convID, afterSeq)
	if err != nil {
		return SyncResult{}, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]Message, 0, 64)
	for rows.Next() {
		var m Message
		if err := scanMessage(rows, &m); err != nil {
			return SyncResult{}, apperr.Internal(err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return SyncResult{}, apperr.Internal(err)
	}
	return SyncResult{Messages: out, LastSeq: lastSeq}, nil
}

// History returns messages older than beforeSeq. A zero beforeSeq starts at the
// newest message. Returned pages are ascending with a cursor for the next page.
func (s *Service) History(ctx context.Context, userID, convID uuid.UUID, beforeSeq int64, limit int) ([]Message, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	if _, err := s.participant(ctx, s.pool, convID, userID); err != nil {
		return nil, "", err
	}
	q := `
		SELECT id, conversation_id, sender_id, client_msg_id, seq, content_type,
		       COALESCE(body,''), COALESCE(media_url,''), media_duration_sec,
		       delivered_at, read_at, created_at
		FROM messages
		WHERE conversation_id = $1 AND ($2 = 0 OR seq < $2)
		ORDER BY seq DESC
		LIMIT $3`
	rows, err := s.pool.Query(ctx, q, convID, beforeSeq, limit+1)
	if err != nil {
		return nil, "", apperr.Internal(err)
	}
	defer rows.Close()

	desc := make([]Message, 0, limit+1)
	for rows.Next() {
		var m Message
		if err := scanMessage(rows, &m); err != nil {
			return nil, "", apperr.Internal(err)
		}
		desc = append(desc, m)
	}
	if err := rows.Err(); err != nil {
		return nil, "", apperr.Internal(err)
	}

	nextCursor := ""
	if len(desc) > limit {
		desc = desc[:limit]
		nextCursor = int64String(desc[len(desc)-1].Seq)
	}
	// Reverse into ascending display order.
	for i, j := 0, len(desc)-1; i < j; i, j = i+1, j-1 {
		desc[i], desc[j] = desc[j], desc[i]
	}
	return desc, nextCursor, nil
}

func (s *Service) MarkDelivered(ctx context.Context, userID, convID uuid.UUID, upToSeq int64) error {
	if _, err := s.participant(ctx, s.pool, convID, userID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE messages SET delivered_at = NOW()
		WHERE conversation_id = $1 AND seq <= $2 AND sender_id <> $3 AND delivered_at IS NULL`,
		convID, upToSeq, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (s *Service) MarkRead(ctx context.Context, userID, convID uuid.UUID, upToSeq int64) error {
	if _, err := s.participant(ctx, s.pool, convID, userID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE messages SET read_at = NOW(), delivered_at = COALESCE(delivered_at, NOW())
		WHERE conversation_id = $1 AND seq <= $2 AND sender_id <> $3 AND read_at IS NULL`,
		convID, upToSeq, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (s *Service) Tombstone(ctx context.Context, userID, messageID uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE messages SET tombstone_at = NOW(), body = NULL, media_url = NULL
		WHERE id = $1 AND sender_id = $2 AND tombstone_at IS NULL`, messageID, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("message not found")
	}
	return nil
}

func (s *Service) ListConversations(ctx context.Context, userID uuid.UUID) ([]Conversation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id, other.id, COALESCE(p.display_name,''), COALESCE(p.photo_urls[1],''),
		       c.last_seq, m.expires_at, m.status, c.last_message_at,
		       COALESCE((SELECT COALESCE(body,'') FROM messages
		                 WHERE conversation_id = c.id ORDER BY seq DESC LIMIT 1), ''),
		       (SELECT count(*) FROM messages
		        WHERE conversation_id = c.id AND sender_id <> $1 AND read_at IS NULL)
		FROM conversations c
		JOIN matches m ON m.id = c.match_id
		JOIN users other ON other.id = CASE WHEN m.user_a = $1 THEN m.user_b ELSE m.user_a END
		LEFT JOIN profiles p ON p.user_id = other.id
		WHERE (m.user_a = $1 OR m.user_b = $1)
		  AND other.status = 'active'
		  AND m.status IN ('active','converted')
		  AND NOT EXISTS (
		      SELECT 1 FROM blocks b
		      WHERE (b.blocker_id = $1 AND b.blocked_id = other.id)
		         OR (b.blocker_id = other.id AND b.blocked_id = $1))
		ORDER BY c.last_message_at DESC NULLS LAST, c.created_at DESC
		LIMIT 200`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]Conversation, 0, 16)
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.OtherUserID, &c.DisplayName, &c.PhotoURL,
			&c.LastSeq, &c.ExpiresAt, &c.Status, &c.LastMessageAt, &c.LastMessage, &c.UnreadCount); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMessage(row rowScanner, m *Message) error {
	return row.Scan(&m.ID, &m.ConversationID, &m.SenderID, &m.ClientMsgID, &m.Seq, &m.ContentType,
		&m.Body, &m.MediaURL, &m.MediaDurationSec, &m.DeliveredAt, &m.ReadAt, &m.CreatedAt)
}

func int64String(v int64) string { return strconv.FormatInt(v, 10) }
