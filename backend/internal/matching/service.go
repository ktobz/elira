package matching

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/platform/apperr"
	"elira/internal/platform/dbutil"
)

const matchWindow = 48 * time.Hour

type Result struct {
	InteractionID  uuid.UUID  `json:"interaction_id"`
	Status         string     `json:"status"`
	Matched        bool       `json:"matched"`
	MatchID        *uuid.UUID `json:"match_id,omitempty"`
	ConversationID *uuid.UUID `json:"conversation_id,omitempty"`
}

type InteractInput struct {
	TargetID       uuid.UUID
	Action         string
	Note           string
	IdempotencyKey string
}

type Service struct {
	pool   *pgxpool.Pool
	window time.Duration
}

func NewService(pool *pgxpool.Pool, window time.Duration) *Service {
	if window <= 0 {
		window = 24 * time.Hour
	}
	return &Service{pool: pool, window: window}
}

// Interact records a like/pass idempotently and, on a reciprocal like, creates
// the match and conversation in the same transaction as the interaction.
func (s *Service) Interact(ctx context.Context, actor uuid.UUID, in InteractInput) (Result, error) {
	if in.TargetID == uuid.Nil || in.TargetID == actor {
		return Result{}, apperr.Validation("invalid_target", "you cannot interact with yourself")
	}
	switch in.Action {
	case "like", "pass", "super_like":
	default:
		return Result{}, apperr.Validation("invalid_action", "action must be like, pass or super_like")
	}
	key := strings.TrimSpace(in.IdempotencyKey)
	if len(key) < 8 || len(key) > 64 {
		return Result{}, apperr.Validation("invalid_idempotency_key", "idempotency_key must be 8-64 characters")
	}

	var out Result
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Confirm the target exists and there is no block in either direction.
		var active bool
		err := tx.QueryRow(ctx, `
			SELECT u.status = 'active' FROM users u WHERE u.id = $1`, in.TargetID).Scan(&active)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("profile not found")
		}
		if err != nil {
			return apperr.Internal(err)
		}
		if !active {
			return apperr.Validation("target_inactive", "this profile is not available")
		}
		var blocked bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM blocks
				WHERE (blocker_id = $1 AND blocked_id = $2) OR (blocker_id = $2 AND blocked_id = $1))`,
			actor, in.TargetID).Scan(&blocked); err != nil {
			return apperr.Internal(err)
		}
		if blocked {
			return apperr.Forbidden("this interaction is not available")
		}

		var interactionID uuid.UUID
		err = tx.QueryRow(ctx, `
			INSERT INTO interactions (actor_id, target_id, action, note, idempotency_key)
			VALUES ($1, $2, $3, NULLIF($4,''), $5)
			ON CONFLICT (actor_id, idempotency_key) DO NOTHING
			RETURNING id`,
			actor, in.TargetID, in.Action, strings.TrimSpace(in.Note), key).Scan(&interactionID)

		if errors.Is(err, pgx.ErrNoRows) {
			// Replay of an earlier request: return its recorded state.
			replay, rerr := replayResult(ctx, tx, actor, key)
			if rerr != nil {
				return rerr
			}
			out = replay
			return nil
		}
		if err != nil {
			if dbutil.IsUniqueViolation(err) && dbutil.ConstraintName(err) == "uq_actor_target" {
				return apperr.Conflict("you have already interacted with this profile")
			}
			return apperr.Internal(err)
		}

		out = Result{InteractionID: interactionID, Status: "recorded"}

		if in.Action == "pass" {
			return nil
		}

		var reciprocal bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM interactions
				WHERE actor_id = $1 AND target_id = $2 AND action IN ('like','super_like'))`,
			in.TargetID, actor).Scan(&reciprocal); err != nil {
			return apperr.Internal(err)
		}
		if !reciprocal {
			return nil
		}

		a, b := canonicalPair(actor, in.TargetID)
		var matchID uuid.UUID
		var created bool
		err = tx.QueryRow(ctx, `
			INSERT INTO matches (user_a, user_b, expires_at)
			VALUES ($1, $2, NOW() + make_interval(hours => $3))
			ON CONFLICT (user_a, user_b) DO NOTHING
			RETURNING id`, a, b, int(s.window.Hours())).Scan(&matchID)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.QueryRow(ctx, `SELECT id FROM matches WHERE user_a = $1 AND user_b = $2`, a, b).Scan(&matchID); err != nil {
				return apperr.Internal(err)
			}
		} else if err != nil {
			return apperr.Internal(err)
		} else {
			created = true
		}

		var convID uuid.UUID
		err = tx.QueryRow(ctx, `
			INSERT INTO conversations (match_id) VALUES ($1)
			ON CONFLICT (match_id) DO NOTHING
			RETURNING id`, matchID).Scan(&convID)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.QueryRow(ctx, `SELECT id FROM conversations WHERE match_id = $1`, matchID).Scan(&convID); err != nil {
				return apperr.Internal(err)
			}
		} else if err != nil {
			return apperr.Internal(err)
		}

		if created {
			payload, _ := json.Marshal(map[string]any{
				"match_id":        matchID,
				"conversation_id": convID,
				"user_a":          a,
				"user_b":          b,
			})
			if _, err := tx.Exec(ctx, `
				INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
				VALUES ('match', $1, 'match.created', $2)`, matchID, payload); err != nil {
				return apperr.Internal(err)
			}
		}

		out.Status = "matched"
		out.Matched = true
		out.MatchID = &matchID
		out.ConversationID = &convID
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return out, nil
}

func replayResult(ctx context.Context, tx pgx.Tx, actor uuid.UUID, key string) (Result, error) {
	var r Result
	var matchID, convID *uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT i.id, m.id, c.id
		FROM interactions i
		LEFT JOIN matches m
		  ON m.user_a = LEAST(i.actor_id, i.target_id)
		 AND m.user_b = GREATEST(i.actor_id, i.target_id)
		LEFT JOIN conversations c ON c.match_id = m.id
		WHERE i.actor_id = $1 AND i.idempotency_key = $2`, actor, key,
	).Scan(&r.InteractionID, &matchID, &convID)
	if err != nil {
		return Result{}, apperr.Internal(err)
	}
	r.Status = "recorded"
	if matchID != nil {
		r.Matched = true
		r.Status = "matched"
		r.MatchID = matchID
		r.ConversationID = convID
	}
	return r, nil
}

func canonicalPair(x, y uuid.UUID) (uuid.UUID, uuid.UUID) {
	if x.String() < y.String() {
		return x, y
	}
	return y, x
}

type Match struct {
	ID             uuid.UUID `json:"id"`
	OtherUserID    uuid.UUID `json:"other_user_id"`
	DisplayName    string    `json:"display_name"`
	PhotoURL       string    `json:"photo_url"`
	MatchedAt      time.Time `json:"matched_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	Status         string    `json:"status"`
	ConversationID uuid.UUID `json:"conversation_id"`
}

func (s *Service) ListMatches(ctx context.Context, userID uuid.UUID) ([]Match, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT m.id, other.id, COALESCE(p.display_name,''), COALESCE(p.photo_urls[1],''),
		       m.matched_at, m.expires_at, m.status, c.id
		FROM matches m
		JOIN conversations c ON c.match_id = m.id
		JOIN users other
		  ON other.id = CASE WHEN m.user_a = $1 THEN m.user_b ELSE m.user_a END
		LEFT JOIN profiles p ON p.user_id = other.id
		WHERE (m.user_a = $1 OR m.user_b = $1)
		  AND other.status = 'active'
		  AND m.status IN ('active','converted')
		  AND NOT EXISTS (
		      SELECT 1 FROM blocks b
		      WHERE (b.blocker_id = $1 AND b.blocked_id = other.id)
		         OR (b.blocker_id = other.id AND b.blocked_id = $1))
		ORDER BY c.last_message_at DESC NULLS LAST, m.matched_at DESC
		LIMIT 200`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]Match, 0, 16)
	for rows.Next() {
		var m Match
		if err := rows.Scan(&m.ID, &m.OtherUserID, &m.DisplayName, &m.PhotoURL,
			&m.MatchedAt, &m.ExpiresAt, &m.Status, &m.ConversationID); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}
	return out, nil
}

type Admirer struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	PhotoURL    string    `json:"photo_url"`
	City        string    `json:"city"`
	Intent      string    `json:"intent"`
	Note        string    `json:"note,omitempty"`
	Age         int       `json:"age"`
	Verified    bool      `json:"verified"`
	SuperLike   bool      `json:"super_like"`
	LikedAt     time.Time `json:"liked_at"`
}

// Beeline returns members who expressed interest in the viewer and have not yet
// received a response, newest first. It is the read side of intentional pacing:
// the admirer sees the count, the viewer chooses when to reveal.
func (s *Service) Beeline(ctx context.Context, viewer uuid.UUID, limit int) ([]Admirer, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var total int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM interactions i
		JOIN users u ON u.id = i.actor_id AND u.status = 'active'
		WHERE i.target_id = $1 AND i.action IN ('like','super_like')
		  AND NOT EXISTS (SELECT 1 FROM interactions mine
		                  WHERE mine.actor_id = $1 AND mine.target_id = i.actor_id)
		  AND NOT EXISTS (SELECT 1 FROM blocks b
		                  WHERE (b.blocker_id = $1 AND b.blocked_id = i.actor_id)
		                     OR (b.blocker_id = i.actor_id AND b.blocked_id = $1))`,
		viewer).Scan(&total); err != nil {
		return nil, 0, apperr.Internal(err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT i.actor_id, COALESCE(p.display_name,''), COALESCE(p.photo_urls[1],''),
		       COALESCE(p.city,''), COALESCE(p.intent,''), COALESCE(i.note,''),
		       date_part('year', age(u.birthdate))::int, u.is_verified,
		       i.action = 'super_like', i.created_at
		FROM interactions i
		JOIN users u ON u.id = i.actor_id AND u.status = 'active'
		LEFT JOIN profiles p ON p.user_id = i.actor_id
		WHERE i.target_id = $1 AND i.action IN ('like','super_like')
		  AND NOT EXISTS (SELECT 1 FROM interactions mine
		                  WHERE mine.actor_id = $1 AND mine.target_id = i.actor_id)
		  AND NOT EXISTS (SELECT 1 FROM blocks b
		                  WHERE (b.blocker_id = $1 AND b.blocked_id = i.actor_id)
		                     OR (b.blocker_id = i.actor_id AND b.blocked_id = $1))
		ORDER BY i.created_at DESC
		LIMIT $2`, viewer, limit)
	if err != nil {
		return nil, 0, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]Admirer, 0, limit)
	for rows.Next() {
		var a Admirer
		if err := rows.Scan(&a.UserID, &a.DisplayName, &a.PhotoURL, &a.City, &a.Intent,
			&a.Note, &a.Age, &a.Verified, &a.SuperLike, &a.LikedAt); err != nil {
			return nil, 0, apperr.Internal(err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, apperr.Internal(err)
	}
	return out, total, nil
}