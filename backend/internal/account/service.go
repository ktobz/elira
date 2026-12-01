package account

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"elira/internal/platform/apperr"
)

type Export struct {
	ID        uuid.UUID  `json:"id"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type Service struct {
	pool      *pgxpool.Pool
	exportDir string
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// NewServiceWithExports enables real export archive generation. The worker and
// the API must point at the same directory for downloads to resolve.
func NewServiceWithExports(pool *pgxpool.Pool, exportDir string) *Service {
	return &Service{pool: pool, exportDir: exportDir}
}

// RequestExport creates a background export job. The archive is prepared out of
// band and expires after 48 hours.
func (s *Service) RequestExport(ctx context.Context, userID uuid.UUID) (Export, error) {
	var e Export
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO data_exports (user_id, status, expires_at)
			VALUES ($1, 'queued', NOW() + interval '48 hours')
			RETURNING id, status, expires_at, created_at`, userID,
		).Scan(&e.ID, &e.Status, &e.ExpiresAt, &e.CreatedAt)
		if err != nil {
			return apperr.Internal(err)
		}
		payload, _ := json.Marshal(map[string]any{"export_id": e.ID, "user_id": userID})
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
			VALUES ('export', $1, 'account.export.requested', $2)`, e.ID, payload); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return Export{}, err
	}
	return e, nil
}

func (s *Service) ListExports(ctx context.Context, userID uuid.UUID) ([]Export, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, status, expires_at, created_at FROM data_exports
		WHERE user_id = $1 ORDER BY created_at DESC LIMIT 20`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	out := make([]Export, 0, 4)
	for rows.Next() {
		var e Export
		if err := rows.Scan(&e.ID, &e.Status, &e.ExpiresAt, &e.CreatedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Pause hides the profile and blocks new interactions while preserving data.
func (s *Service) Pause(ctx context.Context, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET status = 'paused', updated_at = NOW() WHERE id = $1`, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'account.paused')`, userID)
	return nil
}

func (s *Service) Resume(ctx context.Context, userID uuid.UUID) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET status = 'active', updated_at = NOW() WHERE id = $1`, userID); err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_deletions SET status = 'cancelled'
			WHERE user_id = $1 AND status = 'scheduled'`, userID); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'account.resumed')`, userID)
	return nil
}

// Delete schedules deletion after a 30-day cooling-off period. The account is
// immediately removed from discovery and all sessions are revoked.
func (s *Service) Delete(ctx context.Context, userID uuid.UUID, password string) error {
	var hash string
	if err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("account not found")
		}
		return apperr.Internal(err)
	}
	if strings.TrimSpace(password) == "" {
		return apperr.Validation("password_required", "password confirmation is required")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return apperr.Unauthorized("password is incorrect")
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE users SET status = 'deleted', updated_at = NOW() WHERE id = $1`, userID); err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO account_deletions (user_id, purge_after)
			VALUES ($1, NOW() + interval '30 days')
			ON CONFLICT (user_id) DO UPDATE
			SET status = 'scheduled', scheduled_at = NOW(), purge_after = NOW() + interval '30 days'
			WHERE account_deletions.status <> 'completed'`, userID); err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return apperr.Internal(err)
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'account.deletion_scheduled')`, userID)
	return nil
}

// PurgeDue anonymises accounts whose cooling-off period has ended. Financial
// records are retained for seven years; conversation content is removed.
func (s *Service) PurgeDue(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT user_id FROM account_deletions
		WHERE status = 'scheduled' AND purge_after <= NOW()
		ORDER BY purge_after ASC
		LIMIT $1`, limit)
	if err != nil {
		return 0, apperr.Internal(err)
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, apperr.Internal(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, apperr.Internal(err)
	}

	purged := 0
	for _, id := range ids {
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			for _, stmt := range []string{
				`DELETE FROM profiles WHERE user_id = $1`,
				`DELETE FROM verification_submissions WHERE user_id = $1`,
				`DELETE FROM data_exports WHERE user_id = $1`,
				`DELETE FROM interactions WHERE actor_id = $1 OR target_id = $1`,
				`DELETE FROM matches WHERE user_a = $1 OR user_b = $1`,
				`DELETE FROM blocks WHERE blocker_id = $1 OR blocked_id = $1`,
				`DELETE FROM reports WHERE reporter_id = $1 OR reported_id = $1`,
				`DELETE FROM notification_prefs WHERE user_id = $1`,
			} {
				if _, err := tx.Exec(ctx, stmt, id); err != nil {
					return apperr.Internal(err)
				}
			}
			if _, err := tx.Exec(ctx, `
				UPDATE users
				SET email = 'deleted+' || id::text || '@elira.invalid',
				    phone_number = NULL,
				    password_hash = '!',
				    status = 'deleted',
				    updated_at = NOW()
				WHERE id = $1`, id); err != nil {
				return apperr.Internal(err)
			}
			if _, err := tx.Exec(ctx, `
				UPDATE account_deletions SET status = 'completed', completed_at = NOW()
				WHERE user_id = $1`, id); err != nil {
				return apperr.Internal(err)
			}
			_, err := tx.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'account.purged')`, id)
			return err
		})
		if err != nil {
			return purged, err
		}
		purged++
	}
	return purged, nil
}

// BuildExport renders a private ZIP archive with the member's account,
// profile, matches, conversations, messages, interactions, reports, billing
// history and verification outcomes. It is idempotent and atomic.
func (s *Service) BuildExport(ctx context.Context, exportID uuid.UUID) error {
	if s.exportDir == "" {
		return apperr.Internal(errors.New("account: export directory not configured"))
	}
	if err := os.MkdirAll(s.exportDir, 0o755); err != nil {
		return apperr.Internal(err)
	}

	var userID uuid.UUID
	var status string
	if err := s.pool.QueryRow(ctx, `
		SELECT user_id, status FROM data_exports WHERE id = $1`, exportID).Scan(&userID, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("export not found")
		}
		return apperr.Internal(err)
	}
	if status == "ready" {
		return nil
	}

	files := map[string][]byte{}
	queries := map[string]string{
		"account.json": `SELECT jsonb_build_object(
			'id', id, 'email', email, 'phone_number', phone_number,
			'birthdate', birthdate, 'is_verified', is_verified,
			'verification_tier', verification_tier, 'status', status,
			'created_at', created_at, 'updated_at', updated_at)
			FROM users WHERE id = $1`,
		"profile.json": `SELECT COALESCE(to_jsonb(p), 'null'::jsonb) FROM profiles p WHERE user_id = $1`,
		"matches.json": `SELECT COALESCE(jsonb_agg(to_jsonb(m) ORDER BY m.matched_at), '[]'::jsonb)
			FROM matches m WHERE m.user_a = $1 OR m.user_b = $1`,
		"conversations.json": `SELECT COALESCE(jsonb_agg(to_jsonb(c) ORDER BY c.created_at), '[]'::jsonb)
			FROM conversations c JOIN matches m ON m.id = c.match_id
			WHERE m.user_a = $1 OR m.user_b = $1`,
		"messages.json": `SELECT COALESCE(jsonb_agg(to_jsonb(msg) ORDER BY msg.created_at), '[]'::jsonb)
			FROM messages msg
			JOIN conversations c ON c.id = msg.conversation_id
			JOIN matches m ON m.id = c.match_id
			WHERE m.user_a = $1 OR m.user_b = $1`,
		"interactions_sent.json": `SELECT COALESCE(jsonb_agg(to_jsonb(i) ORDER BY i.created_at), '[]'::jsonb)
			FROM interactions i WHERE i.actor_id = $1`,
		"reports_filed.json": `SELECT COALESCE(jsonb_agg(jsonb_build_object(
				'id', id, 'reported_id', reported_id, 'reason', reason, 'severity', severity,
				'status', status, 'decision', decision, 'created_at', created_at,
				'evidence_included', evidence_ciphertext IS NOT NULL) ORDER BY created_at), '[]'::jsonb)
			FROM reports WHERE reporter_id = $1`,
		"payments.json": `SELECT COALESCE(jsonb_agg(jsonb_build_object(
				'id', id, 'provider', provider, 'reference', reference, 'tier', tier,
				'amount_minor', amount_minor, 'currency', currency, 'status', status,
				'created_at', created_at) ORDER BY created_at), '[]'::jsonb)
			FROM payments WHERE user_id = $1`,
		"subscriptions.json": `SELECT COALESCE(jsonb_agg(jsonb_build_object(
				'id', id, 'tier', tier, 'provider', provider, 'status', status,
				'currency', currency, 'price_minor', price_minor,
				'current_period_end', current_period_end, 'cancel_at_period_end', cancel_at_period_end,
				'created_at', created_at) ORDER BY created_at), '[]'::jsonb)
			FROM subscriptions WHERE user_id = $1`,
		"verification.json": `SELECT COALESCE(jsonb_agg(jsonb_build_object(
				'id', id, 'status', status, 'reason', reason, 'created_at', created_at,
				'decided_at', decided_at) ORDER BY created_at), '[]'::jsonb)
			FROM verification_submissions WHERE user_id = $1`,
	}
	for name, query := range queries {
		raw, err := s.jsonb(ctx, query, userID)
		if err != nil {
			return err
		}
		files[name] = raw
	}

	manifest, _ := json.MarshalIndent(map[string]any{
		"export_id":   exportID,
		"user_id":     userID,
		"generated_at": time.Now().UTC(),
		"files":       keys(files),
		"note":        "ELIRA data export. Verification images and payment card data are never stored.",
	}, "", "  ")
	files["manifest.json"] = manifest

	finalPath := filepath.Join(s.exportDir, exportID.String()+".zip")
	tmpPath := finalPath + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return apperr.Internal(err)
	}
	zw := zip.NewWriter(out)
	writeErr := error(nil)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			writeErr = err
			break
		}
		if _, err := w.Write(body); err != nil {
			writeErr = err
			break
		}
	}
	if closeErr := zw.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if closeErr := out.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		_ = os.Remove(tmpPath)
		return apperr.Internal(writeErr)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return apperr.Internal(err)
	}

	if _, err := s.pool.Exec(ctx, `
		UPDATE data_exports
		SET status = 'ready', object_key = $2,
		    expires_at = COALESCE(expires_at, NOW() + interval '48 hours')
		WHERE id = $1 AND status = 'queued'`, exportID, exportID.String()+".zip"); err != nil {
		return apperr.Internal(err)
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target_type, target_id)
		VALUES ($1, 'account.export_built', 'export', $2)`, userID, exportID)
	return nil
}

// ExportPath resolves a ready, unexpired export owned by the member.
func (s *Service) ExportPath(ctx context.Context, userID, exportID uuid.UUID) (string, error) {
	if s.exportDir == "" {
		return "", apperr.Internal(errors.New("account: export directory not configured"))
	}
	var status string
	var expiresAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT status, expires_at FROM data_exports WHERE id = $1 AND user_id = $2`,
		exportID, userID).Scan(&status, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperr.NotFound("export not found")
	}
	if err != nil {
		return "", apperr.Internal(err)
	}
	if status != "ready" {
		return "", apperr.Conflict("export is still being prepared")
	}
	if expiresAt != nil && time.Now().After(*expiresAt) {
		return "", apperr.NotFound("export has expired")
	}
	path := filepath.Join(s.exportDir, exportID.String()+".zip")
	if _, err := os.Stat(path); err != nil {
		return "", apperr.NotFound("export file is unavailable")
	}
	return path, nil
}

func (s *Service) jsonb(ctx context.Context, query string, args ...any) ([]byte, error) {
	var raw []byte
	if err := s.pool.QueryRow(ctx, query, args...).Scan(&raw); err != nil {
		return nil, apperr.Internal(err)
	}
	return raw, nil
}

func keys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}