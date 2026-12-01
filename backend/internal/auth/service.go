package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"elira/internal/platform/apperr"
	"elira/internal/platform/dbutil"
	"elira/internal/platform/token"
)

type User struct {
	ID               uuid.UUID `json:"id"`
	Email            string    `json:"email"`
	Phone            *string   `json:"phone_number,omitempty"`
	Birthdate        time.Time `json:"birthdate"`
	IsVerified       bool      `json:"is_verified"`
	VerificationTier string    `json:"verification_tier"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

type Tokens struct {
	AccessToken      string    `json:"access_token"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshToken     string    `json:"refresh_token"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

type RegisterInput struct {
	Email     string
	Password  string
	Birthdate time.Time
	Phone     string
	DeviceID  string
}

type Service struct {
	pool       *pgxpool.Pool
	tokens     *token.Manager
	refreshTTL time.Duration
	bcryptCost int
	now        func() time.Time
}

func NewService(pool *pgxpool.Pool, tokens *token.Manager, refreshTTL time.Duration) *Service {
	return &Service{pool: pool, tokens: tokens, refreshTTL: refreshTTL, bcryptCost: 12, now: time.Now}
}

func (s *Service) SetBcryptCostForTests(cost int) { s.bcryptCost = cost }

func (s *Service) Register(ctx context.Context, in RegisterInput) (User, Tokens, error) {
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return User{}, Tokens{}, err
	}
	if err := validatePassword(in.Password); err != nil {
		return User{}, Tokens{}, err
	}
	if err := validateAdult(in.Birthdate, s.now()); err != nil {
		return User{}, Tokens{}, err
	}
	if in.DeviceID == "" {
		return User{}, Tokens{}, apperr.Validation("device_required", "X-Device-ID header is required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.bcryptCost)
	if err != nil {
		return User{}, Tokens{}, apperr.Internal(err)
	}

	var phone *string
	if p := strings.TrimSpace(in.Phone); p != "" {
		phone = &p
	}

	var u User
	err = s.pool.QueryRow(ctx, `
		INSERT INTO users (email, phone_number, password_hash, birthdate)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, phone_number, birthdate, is_verified, verification_tier, status, created_at`,
		email, phone, string(hash), in.Birthdate.Format("2006-01-02"),
	).Scan(&u.ID, &u.Email, &u.Phone, &u.Birthdate, &u.IsVerified, &u.VerificationTier, &u.Status, &u.CreatedAt)
	if err != nil {
		if dbutil.IsUniqueViolation(err) {
			return User{}, Tokens{}, apperr.Conflict("an account with that email or phone already exists")
		}
		return User{}, Tokens{}, apperr.Internal(err)
	}

	toks, err := s.issueSession(ctx, s.pool, u.ID, in.DeviceID, nil)
	if err != nil {
		return User{}, Tokens{}, err
	}
	return u, toks, nil
}

func (s *Service) Login(ctx context.Context, email, password, deviceID string) (User, Tokens, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return User{}, Tokens{}, apperr.Unauthorized("invalid credentials")
	}
	if deviceID == "" {
		return User{}, Tokens{}, apperr.Validation("device_required", "X-Device-ID header is required")
	}

	var u User
	var hash string
	err = s.pool.QueryRow(ctx, `
		SELECT id, email, phone_number, password_hash, birthdate, is_verified, verification_tier, status, created_at
		FROM users WHERE lower(email) = $1`, email,
	).Scan(&u.ID, &u.Email, &u.Phone, &hash, &u.Birthdate, &u.IsVerified, &u.VerificationTier, &u.Status, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		// Constant-ish work to avoid a trivial user-enumeration timing oracle.
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$12$invalidinvalidinvalidinvalidinvalidinvalidinvalidinvalidinv"), []byte(password))
		return User{}, Tokens{}, apperr.Unauthorized("invalid credentials")
	}
	if err != nil {
		return User{}, Tokens{}, apperr.Internal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return User{}, Tokens{}, apperr.Unauthorized("invalid credentials")
	}
	if u.Status == "banned" {
		return User{}, Tokens{}, apperr.Forbidden("this account is suspended")
	}
	if u.Status == "deleted" {
		return User{}, Tokens{}, apperr.Forbidden("this account is scheduled for deletion")
	}

	toks, err := s.issueSession(ctx, s.pool, u.ID, deviceID, nil)
	if err != nil {
		return User{}, Tokens{}, err
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'auth.login')`, u.ID)
	return u, toks, nil
}

// Refresh rotates a refresh token. The presented token is revoked and a new
// token bound to the same device is issued. Reuse of a rotated token is denied.
func (s *Service) Refresh(ctx context.Context, presented, deviceID string) (Tokens, error) {
	if presented == "" || deviceID == "" {
		return Tokens{}, apperr.Unauthorized("refresh token and device are required")
	}
	hash := hashToken(presented)

	var out Tokens
	var userID, oldID uuid.UUID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var storedDevice string
		var expiresAt time.Time
		var revokedAt *time.Time
		err := tx.QueryRow(ctx, `
			SELECT id, user_id, device_id, expires_at, revoked_at
			FROM refresh_tokens WHERE token_hash = $1 FOR UPDATE`, hash,
		).Scan(&oldID, &userID, &storedDevice, &expiresAt, &revokedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.Unauthorized("invalid refresh token")
		}
		if err != nil {
			return apperr.Internal(err)
		}
		if revokedAt != nil || s.now().After(expiresAt) || storedDevice != deviceID {
			return apperr.Unauthorized("refresh token is expired, revoked or bound to another device")
		}
		if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, oldID); err != nil {
			return apperr.Internal(err)
		}
		var err2 error
		out, err2 = s.issueSession(ctx, tx, userID, deviceID, &oldID)
		return err2
	})
	if err != nil {
		return Tokens{}, err
	}
	return out, nil
}

func (s *Service) Logout(ctx context.Context, presented string) error {
	if presented == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`,
		hashToken(presented))
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// RevokeAllSessions is used on password change and account deletion.
func (s *Service) RevokeAllSessions(ctx context.Context, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, current, next string) error {
	if err := validatePassword(next); err != nil {
		return err
	}
	var hash string
	if err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("user not found")
		}
		return apperr.Internal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(current)); err != nil {
		return apperr.Unauthorized("current password is incorrect")
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(next), s.bcryptCost)
	if err != nil {
		return apperr.Internal(err)
	}
	if _, err := s.pool.Exec(ctx,
		`UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, string(newHash)); err != nil {
		return apperr.Internal(err)
	}
	if err := s.RevokeAllSessions(ctx, userID); err != nil {
		return err
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'auth.password_changed')`, userID)
	return nil
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (s *Service) issueSession(ctx context.Context, q execer, userID uuid.UUID, deviceID string, rotatedFrom *uuid.UUID) (Tokens, error) {
	access, exp, err := s.tokens.IssueAccess(userID, deviceID)
	if err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	refresh, err := newOpaqueToken()
	if err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	refreshExp := s.now().Add(s.refreshTTL)
	_, err = q.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, device_id, expires_at, rotated_from)
		VALUES ($1, $2, $3, $4, $5)`,
		userID, hashToken(refresh), deviceID, refreshExp, rotatedFrom)
	if err != nil {
		return Tokens{}, apperr.Internal(err)
	}
	return Tokens{
		AccessToken:      access,
		AccessExpiresAt:  exp,
		RefreshToken:     refresh,
		RefreshExpiresAt: refreshExp,
	}, nil
}

func newOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func normalizeEmail(raw string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(e)
	if err != nil || addr.Address != e || !strings.Contains(e, ".") {
		return "", apperr.Validation("invalid_email", "a valid email address is required")
	}
	return e, nil
}

func validatePassword(p string) error {
	if len(p) < 10 {
		return apperr.Validation("weak_password", "password must be at least 10 characters")
	}
	if len(p) > 200 {
		return apperr.Validation("weak_password", "password must be at most 200 characters")
	}
	return nil
}

func validateAdult(birthdate time.Time, now time.Time) error {
	if birthdate.IsZero() || birthdate.After(now) {
		return apperr.Validation("invalid_birthdate", "a valid birthdate is required")
	}
	eighteen := now.AddDate(-18, 0, 0)
	if birthdate.After(eighteen) {
		return apperr.Validation("underage", "you must be at least 18 to use ELIRA")
	}
	if birthdate.Before(now.AddDate(-120, 0, 0)) {
		return apperr.Validation("invalid_birthdate", "birthdate is not plausible")
	}
	return nil
}

// GetByID is used by handlers that need the current account.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, phone_number, birthdate, is_verified, verification_tier, status, created_at
		FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Email, &u.Phone, &u.Birthdate, &u.IsVerified, &u.VerificationTier, &u.Status, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.NotFound("user not found")
	}
	if err != nil {
		return User{}, apperr.Internal(err)
	}
	return u, nil
}

// MarkVerified promotes a user after a verification decision.
func (s *Service) MarkVerified(ctx context.Context, userID uuid.UUID, tier string) error {
	if tier != "photo" && tier != "id" {
		return fmt.Errorf("auth: unknown verification tier %q", tier)
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE users SET is_verified = TRUE, verification_tier = $2, updated_at = NOW() WHERE id = $1`,
		userID, tier)
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}
