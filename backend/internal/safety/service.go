package safety

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/platform/apperr"
)

type Report struct {
	ID               uuid.UUID `json:"id"`
	ReporterID       uuid.UUID `json:"reporter_id"`
	ReportedID       uuid.UUID `json:"reported_id"`
	Reason           string    `json:"reason"`
	Severity         string    `json:"severity"`
	Status           string    `json:"status"`
	SLADeadline      time.Time `json:"sla_deadline"`
	EvidenceIncluded bool      `json:"evidence_included"`
	CreatedAt        time.Time `json:"created_at"`
}

type ReportInput struct {
	ReportedID      uuid.UUID
	Reason          string
	Notes           string
	IncludeEvidence bool
	ConversationID  *uuid.UUID
}

type Service struct {
	pool *pgxpool.Pool
	key  []byte
	sla  map[string]time.Duration
}

func NewService(pool *pgxpool.Pool, evidenceKey []byte, sla map[string]time.Duration) *Service {
	sum := sha256.Sum256(evidenceKey)
	return &Service{pool: pool, key: sum[:], sla: sla}
}

var criticalReasons = map[string]bool{
	"threat": true, "exploitation": true, "csam": true, "self_harm": true, "violence": true,
}
var highReasons = map[string]bool{
	"harassment": true, "impersonation": true, "solicitation": true, "scam": true,
}

func severityFor(reason string) string {
	switch {
	case criticalReasons[reason]:
		return "critical"
	case highReasons[reason]:
		return "high"
	default:
		return "normal"
	}
}

// Report records a safety report, optionally preserving an encrypted snapshot of
// the most recent messages as evidence, and immediately severs contact.
func (s *Service) Report(ctx context.Context, reporter uuid.UUID, in ReportInput) (Report, error) {
	if in.ReportedID == uuid.Nil || in.ReportedID == reporter {
		return Report{}, apperr.Validation("invalid_target", "select a valid profile to report")
	}
	reason := strings.ToLower(strings.TrimSpace(in.Reason))
	if reason == "" {
		return Report{}, apperr.Validation("invalid_reason", "a report reason is required")
	}
	severity := severityFor(reason)
	sla := s.sla[severity]
	if sla <= 0 {
		sla = 24 * time.Hour
	}

	var ciphertext []byte
	if in.IncludeEvidence {
		if in.ConversationID == nil {
			return Report{}, apperr.Validation("missing_conversation", "conversation_id is required to attach evidence")
		}
		snapshot, err := s.snapshot(ctx, *in.ConversationID, reporter, in.ReportedID)
		if err != nil {
			return Report{}, err
		}
		raw, _ := json.Marshal(snapshot)
		ciphertext, err = s.seal(raw)
		if err != nil {
			return Report{}, apperr.Internal(err)
		}
	}

	var r Report
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO reports (reporter_id, reported_id, reason, notes, evidence_ciphertext,
			                     severity, sla_deadline)
			VALUES ($1,$2,$3,NULLIF($4,''),$5,$6,NOW() + ($7::bigint * interval '1 second'))
			RETURNING id, severity, status, sla_deadline, created_at`,
			reporter, in.ReportedID, reason, strings.TrimSpace(in.Notes), ciphertext,
			severity, int64(sla.Seconds()),
		).Scan(&r.ID, &r.Severity, &r.Status, &r.SLADeadline, &r.CreatedAt)
		if err != nil {
			return apperr.Internal(err)
		}
		r.ReporterID = reporter
		r.ReportedID = in.ReportedID
		r.Reason = reason
		r.EvidenceIncluded = ciphertext != nil

		if err := upsertBlock(ctx, tx, reporter, in.ReportedID); err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]any{
			"report_id": r.ID, "severity": severity, "reason": reason,
			"reported_id": in.ReportedID,
		})
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
			VALUES ('report', $1, 'safety.report.created', $2)`, r.ID, payload); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return r, nil
}

func (s *Service) Block(ctx context.Context, blocker, blocked uuid.UUID) error {
	if blocker == blocked || blocked == uuid.Nil {
		return apperr.Validation("invalid_target", "select a valid profile to block")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := upsertBlock(ctx, tx, blocker, blocked); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target_type, target_id)
			VALUES ($1, 'safety.block', 'user', $2)`, blocker, blocked)
		return nil
	})
}

func upsertBlock(ctx context.Context, tx pgx.Tx, blocker, blocked uuid.UUID) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO blocks (blocker_id, blocked_id) VALUES ($1,$2)
		ON CONFLICT (blocker_id, blocked_id) DO NOTHING`, blocker, blocked); err != nil {
		return apperr.Internal(err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE matches SET status = 'unmatched'
		WHERE status IN ('active','converted')
		  AND ((user_a = LEAST($1::uuid,$2::uuid) AND user_b = GREATEST($1::uuid,$2::uuid)))`,
		blocker, blocked); err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (s *Service) Unblock(ctx context.Context, blocker, blocked uuid.UUID) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM blocks WHERE blocker_id = $1 AND blocked_id = $2`, blocker, blocked)
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

type BlockedUser struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	PhotoURL    string    `json:"photo_url"`
	BlockedAt   time.Time `json:"blocked_at"`
}

func (s *Service) ListBlocked(ctx context.Context, userID uuid.UUID) ([]BlockedUser, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.blocked_id, COALESCE(p.display_name,''), COALESCE(p.photo_urls[1],''), b.created_at
		FROM blocks b LEFT JOIN profiles p ON p.user_id = b.blocked_id
		WHERE b.blocker_id = $1
		ORDER BY b.created_at DESC
		LIMIT 200`, userID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]BlockedUser, 0, 8)
	for rows.Next() {
		var b BlockedUser
		if err := rows.Scan(&b.UserID, &b.DisplayName, &b.PhotoURL, &b.BlockedAt); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Service) snapshot(ctx context.Context, convID, reporter, reported uuid.UUID) ([]map[string]any, error) {
	var member bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM conversations c JOIN matches m ON m.id = c.match_id
		               WHERE c.id = $1 AND (m.user_a = $2 OR m.user_b = $2))`,
		convID, reporter).Scan(&member); err != nil {
		return nil, apperr.Internal(err)
	}
	if !member {
		return nil, apperr.Forbidden("you cannot attach evidence from this conversation")
	}
	rows, err := s.pool.Query(ctx, `
		SELECT sender_id, seq, content_type, COALESCE(body,''), created_at
		FROM messages
		WHERE conversation_id = $1 AND (sender_id = $2 OR sender_id = $3)
		ORDER BY seq DESC LIMIT 10`, convID, reporter, reported)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()

	var out []map[string]any
	for rows.Next() {
		var sender uuid.UUID
		var seq int64
		var ctype, body string
		var created time.Time
		if err := rows.Scan(&sender, &seq, &ctype, &body, &created); err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, map[string]any{
			"sender_id": sender, "seq": seq, "content_type": ctype,
			"body": body, "created_at": created,
		})
	}
	return out, rows.Err()
}

func (s *Service) seal(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Open is exposed for reviewers/tests and is intentionally not wired to any
// public endpoint.
func (s *Service) Open(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, errors.New("empty evidence")
	}
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("evidence too short")
	}
	nonce, data := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, data, nil)
}



type AdminReport struct {
	ID               uuid.UUID  `json:"id"`
	ReporterID       uuid.UUID  `json:"reporter_id"`
	ReportedID       uuid.UUID  `json:"reported_id"`
	ReporterName     string     `json:"reporter_name"`
	ReportedName     string     `json:"reported_name"`
	ReportedStatus   string     `json:"reported_status"`
	Reason           string     `json:"reason"`
	Severity         string     `json:"severity"`
	Status           string     `json:"status"`
	SLADeadline      time.Time  `json:"sla_deadline"`
	EvidenceIncluded bool       `json:"evidence_included"`
	Decision         string     `json:"decision,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	ResolvedAt       *time.Time `json:"resolved_at,omitempty"`
}

// ListReports powers the moderation queue. Critical reports sort first, then
// high, then normal; within a severity the oldest SLA deadline wins.
func (s *Service) ListReports(ctx context.Context, status string, limit int) ([]AdminReport, error) {
	switch status {
	case "", "pending", "all", "reviewing", "resolved", "dismissed":
	default:
		return nil, apperr.Validation("invalid_status", "status must be pending, reviewing, resolved, dismissed or all")
	}
	if status == "" {
		status = "pending"
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.reporter_id, r.reported_id,
		       COALESCE(rp.display_name,''), COALESCE(pp.display_name,''),
		       u.status, r.reason, r.severity, r.status, r.sla_deadline,
		       (r.evidence_ciphertext IS NOT NULL), COALESCE(r.decision,''),
		       r.created_at, r.resolved_at
		FROM reports r
		JOIN users u ON u.id = r.reported_id
		LEFT JOIN profiles rp ON rp.user_id = r.reporter_id
		LEFT JOIN profiles pp ON pp.user_id = r.reported_id
		WHERE ($1 = 'all' OR r.status = $1)
		ORDER BY CASE r.severity WHEN 'critical' THEN 0 WHEN 'high' THEN 1 ELSE 2 END,
		         r.sla_deadline ASC
		LIMIT $2`, status, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()

	out := make([]AdminReport, 0, limit)
	for rows.Next() {
		rep, err := scanAdminReport(rows)
		if err != nil {
			return nil, apperr.Internal(err)
		}
		out = append(out, rep)
	}
	return out, rows.Err()
}

func (s *Service) adminReport(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, id uuid.UUID) (AdminReport, error) {
	return scanAdminReport(q.QueryRow(ctx, `
		SELECT r.id, r.reporter_id, r.reported_id,
		       COALESCE(rp.display_name,''), COALESCE(pp.display_name,''),
		       u.status, r.reason, r.severity, r.status, r.sla_deadline,
		       (r.evidence_ciphertext IS NOT NULL), COALESCE(r.decision,''),
		       r.created_at, r.resolved_at
		FROM reports r
		JOIN users u ON u.id = r.reported_id
		LEFT JOIN profiles rp ON rp.user_id = r.reporter_id
		LEFT JOIN profiles pp ON pp.user_id = r.reported_id
		WHERE r.id = $1`, id))
}

type rowScanner interface{ Scan(dest ...any) error }

func scanAdminReport(row rowScanner) (AdminReport, error) {
	var rep AdminReport
	err := row.Scan(&rep.ID, &rep.ReporterID, &rep.ReportedID, &rep.ReporterName, &rep.ReportedName,
		&rep.ReportedStatus, &rep.Reason, &rep.Severity, &rep.Status, &rep.SLADeadline,
		&rep.EvidenceIncluded, &rep.Decision, &rep.CreatedAt, &rep.ResolvedAt)
	return rep, err
}

// DecideReport closes a report and optionally enforces on the reported member.
// "ban" removes the member from discovery and severs every match immediately.
func (s *Service) DecideReport(ctx context.Context, reviewer uuid.UUID, reportID uuid.UUID, action, reason string) (AdminReport, error) {
	switch action {
	case "dismiss", "warn", "ban":
	default:
		return AdminReport{}, apperr.Validation("invalid_action", "action must be dismiss, warn or ban")
	}
	reason = strings.TrimSpace(reason)
	if action == "ban" && reason == "" {
		return AdminReport{}, apperr.Validation("reason_required", "a reason is required to ban a member")
	}

	var out AdminReport
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var reportedID uuid.UUID
		var status string
		err := tx.QueryRow(ctx, `
			SELECT reported_id, status FROM reports WHERE id = $1 FOR UPDATE`, reportID).
			Scan(&reportedID, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("report not found")
		}
		if err != nil {
			return apperr.Internal(err)
		}
		if status != "pending" && status != "reviewing" {
			return apperr.Conflict("report has already been decided")
		}

		newStatus := "resolved"
		if action == "dismiss" {
			newStatus = "dismissed"
		}
		if _, err := tx.Exec(ctx, `
			UPDATE reports SET status = $2, decision = $3, resolved_at = NOW()
			WHERE id = $1`, reportID, newStatus, action); err != nil {
			return apperr.Internal(err)
		}

		if action == "ban" {
			if _, err := tx.Exec(ctx, `
				UPDATE users SET status = 'banned', updated_at = NOW() WHERE id = $1`, reportedID); err != nil {
				return apperr.Internal(err)
			}
			if _, err := tx.Exec(ctx, `
				UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`,
				reportedID); err != nil {
				return apperr.Internal(err)
			}
			if _, err := tx.Exec(ctx, `
				UPDATE matches SET status = 'unmatched'
				WHERE status IN ('active','converted') AND (user_a = $1 OR user_b = $1)`, reportedID); err != nil {
				return apperr.Internal(err)
			}
		}

		meta, _ := json.Marshal(map[string]any{
			"action": action, "reason": reason, "report_id": reportID,
		})
		if _, err := tx.Exec(ctx, `
			INSERT INTO audit_logs (actor_id, action, target_type, target_id, metadata)
			VALUES (NULLIF($1, '00000000-0000-0000-0000-000000000000'::uuid),
			        'safety.report_decided', 'report', $2, $3)`,
			reviewer, reportID, meta); err != nil {
			return apperr.Internal(err)
		}
		payload, _ := json.Marshal(map[string]any{
			"report_id": reportID, "reported_id": reportedID, "action": action,
		})
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
			VALUES ('report', $1, 'safety.report.decided', $2)`, reportID, payload); err != nil {
			return apperr.Internal(err)
		}

		rep, err := s.adminReport(ctx, tx, reportID)
		if err != nil {
			return apperr.Internal(err)
		}
		out = rep
		return nil
	})
	if err != nil {
		return AdminReport{}, err
	}
	return out, nil
}