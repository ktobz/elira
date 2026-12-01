package verification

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
)

type Submission struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Status     string     `json:"status"`
	Reason     string     `json:"reason,omitempty"`
	Confidence *float64   `json:"confidence,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	DecidedAt  *time.Time `json:"decided_at,omitempty"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Submit enqueues a liveness + government ID submission for human review. The
// raw media lives in a private object store; only opaque keys are persisted here.
func (s *Service) Submit(ctx context.Context, userID uuid.UUID, selfieKey, idDocKey string) (Submission, error) {
	selfieKey = strings.TrimSpace(selfieKey)
	idDocKey = strings.TrimSpace(idDocKey)
	if selfieKey == "" || idDocKey == "" {
		return Submission{}, apperr.Validation("missing_documents", "a liveness selfie and a government ID are required")
	}
	var pending int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM verification_submissions
		WHERE user_id = $1 AND status = 'pending'`, userID).Scan(&pending); err != nil {
		return Submission{}, apperr.Internal(err)
	}
	if pending > 0 {
		return Submission{}, apperr.Conflict("a verification review is already in progress")
	}

	var v Submission
	err := s.pool.QueryRow(ctx, `
		INSERT INTO verification_submissions (user_id, selfie_key, id_doc_key, provider, confidence)
		VALUES ($1, $2, $3, 'mock', 0.95)
		RETURNING id, user_id, status, created_at`,
		userID, selfieKey, idDocKey,
	).Scan(&v.ID, &v.UserID, &v.Status, &v.CreatedAt)
	if err != nil {
		return Submission{}, apperr.Internal(err)
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target_type, target_id)
		VALUES ($1, 'verification.submitted', 'verification', $2)`, userID, v.ID)
	return v, nil
}

func (s *Service) Status(ctx context.Context, userID uuid.UUID) (Submission, error) {
	var v Submission
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, status, COALESCE(reason,''), confidence, created_at, decided_at
		FROM verification_submissions
		WHERE user_id = $1
		ORDER BY created_at DESC LIMIT 1`, userID,
	).Scan(&v.ID, &v.UserID, &v.Status, &v.Reason, &v.Confidence, &v.CreatedAt, &v.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, apperr.NotFound("no verification submitted")
	}
	if err != nil {
		return Submission{}, apperr.Internal(err)
	}
	return v, nil
}

// Decide records a review decision. Approving promotes the user's trust tier and
// emits an event for the notification worker.
func (s *Service) Decide(ctx context.Context, reviewer uuid.UUID, submissionID uuid.UUID, approve bool, reason string) (Submission, error) {
	var out Submission
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var status string
		var userID uuid.UUID
		err := tx.QueryRow(ctx, `
			SELECT status, user_id FROM verification_submissions WHERE id = $1 FOR UPDATE`,
			submissionID).Scan(&status, &userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("submission not found")
		}
		if err != nil {
			return apperr.Internal(err)
		}
		if status != "pending" {
			return apperr.Conflict("submission has already been reviewed")
		}

		newStatus := "rejected"
		if approve {
			newStatus = "approved"
			if _, err := tx.Exec(ctx, `
				UPDATE users SET is_verified = TRUE, verification_tier = 'id', updated_at = NOW()
				WHERE id = $1`, userID); err != nil {
				return apperr.Internal(err)
			}
		}

		err = tx.QueryRow(ctx, `
			UPDATE verification_submissions
			SET status = $2, reason = NULLIF($3,''), reviewer_id = $4, decided_at = NOW()
			WHERE id = $1
			RETURNING id, user_id, status, COALESCE(reason,''), confidence, created_at, decided_at`,
			submissionID, newStatus, strings.TrimSpace(reason), reviewer,
		).Scan(&out.ID, &out.UserID, &out.Status, &out.Reason, &out.Confidence, &out.CreatedAt, &out.DecidedAt)
		if err != nil {
			return apperr.Internal(err)
		}

		payload, _ := json.Marshal(map[string]any{
			"submission_id": submissionID, "user_id": userID, "approved": approve,
		})
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
			VALUES ('verification', $1, 'verification.decided', $2)`, submissionID, payload); err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target_type, target_id, metadata)
			VALUES ($1, 'verification.decided', 'verification', $2, $3)`,
			reviewer, submissionID, payload); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return Submission{}, err
	}
	return out, nil
}

func (s *Service) Queue(ctx context.Context, limit int) ([]Submission, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, status, COALESCE(reason,''), confidence, created_at, decided_at
		FROM verification_submissions
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]Submission, 0, limit)
	for rows.Next() {
		var v Submission
		if err := rows.Scan(&v.ID, &v.UserID, &v.Status, &v.Reason, &v.Confidence, &v.CreatedAt, &v.DecidedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
