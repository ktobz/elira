package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/config"
	"elira/internal/platform/apperr"
	"elira/internal/platform/dbutil"
)

type Payment struct {
	ID             uuid.UUID `json:"id"`
	Reference      string    `json:"reference"`
	Tier           string    `json:"tier"`
	AmountMinor    int64     `json:"amount_minor"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	Provider       string    `json:"provider"`
	AuthorizationURL string  `json:"authorization_url,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type CheckoutResult struct {
	Payment          Payment `json:"payment"`
	AuthorizationURL string  `json:"authorization_url"`
}

type Subscription struct {
	ID               uuid.UUID `json:"id"`
	Tier             string    `json:"tier"`
	Status           string    `json:"status"`
	Provider         string    `json:"provider"`
	Currency         string    `json:"currency"`
	PriceMinor       int64     `json:"price_minor"`
	CurrentPeriodEnd time.Time `json:"current_period_end"`
	CancelAtPeriodEnd bool     `json:"cancel_at_period_end"`
}

type Service struct {
	pool     *pgxpool.Pool
	cfg      *config.Config
	provider Provider
	now      func() time.Time
}

func NewService(pool *pgxpool.Pool, cfg *config.Config, provider Provider) *Service {
	return &Service{pool: pool, cfg: cfg, provider: provider, now: time.Now}
}

func (s *Service) PriceFor(tier, currency string) (int64, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency != "USD" && currency != "NGN" {
		return 0, apperr.Validation("invalid_currency", "currency must be USD or NGN")
	}
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case "curated":
		if currency == "USD" {
			return s.cfg.Prices.CuratedUSD, nil
		}
		return s.cfg.Prices.CuratedNGN, nil
	case "preferred":
		if currency == "USD" {
			return s.cfg.Prices.PreferredUSD, nil
		}
		return s.cfg.Prices.PreferredNGN, nil
	case "essential":
		return 0, apperr.Validation("free_tier", "Essential is free and does not require checkout")
	default:
		return 0, apperr.Validation("invalid_tier", "tier must be curated or preferred")
	}
}

// Checkout re-derives price from server configuration (never trusting the client)
// and is idempotent per idempotency key.
func (s *Service) Checkout(ctx context.Context, userID uuid.UUID, tier, currency, idempotencyKey string) (CheckoutResult, error) {
	key := strings.TrimSpace(idempotencyKey)
	if len(key) < 8 || len(key) > 64 {
		return CheckoutResult{}, apperr.Validation("invalid_idempotency_key", "idempotency_key must be 8-64 characters")
	}
	if strings.EqualFold(tier, "essential") {
		return CheckoutResult{}, apperr.Validation("free_tier", "Essential is free and does not require checkout")
	}
	amount, err := s.PriceFor(tier, currency)
	if err != nil {
		return CheckoutResult{}, err
	}
	currency = strings.ToUpper(currency)
	tier = strings.ToLower(tier)

	if existing, ok, err := s.paymentByIdempotency(ctx, userID, key); err != nil {
		return CheckoutResult{}, err
	} else if ok {
		return CheckoutResult{Payment: existing, AuthorizationURL: existing.AuthorizationURL}, nil
	}

	var email string
	if err := s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&email); err != nil {
		return CheckoutResult{}, apperr.Internal(err)
	}
	reference := "elira_" + uuid.NewString()
	init, err := s.provider.Initialize(ctx, InitRequest{
		Reference: reference, AmountMinor: amount, Currency: currency, Email: email,
	})
	if err != nil {
		return CheckoutResult{}, apperr.Wrap(apperr.KindInternal, "provider_error", "payment provider unavailable", err)
	}

	p := Payment{
		Reference: reference, Tier: tier, AmountMinor: amount, Currency: currency,
		Status: "pending", Provider: s.provider.Name(), AuthorizationURL: init.AuthorizationURL,
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO payments (user_id, provider, provider_tx_id, reference, authorization_url,
		                      idempotency_key, tier, amount_minor, currency, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'pending')
		RETURNING id, created_at`,
		userID, s.provider.Name(), init.ProviderTxID, reference, init.AuthorizationURL,
		key, tier, amount, currency,
	).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		if dbutil.IsUniqueViolation(err) {
			if existing, ok, ferr := s.paymentByIdempotency(ctx, userID, key); ferr == nil && ok {
				return CheckoutResult{Payment: existing, AuthorizationURL: existing.AuthorizationURL}, nil
			}
		}
		return CheckoutResult{}, apperr.Internal(err)
	}
	return CheckoutResult{Payment: p, AuthorizationURL: init.AuthorizationURL}, nil
}

func (s *Service) paymentByIdempotency(ctx context.Context, userID uuid.UUID, key string) (Payment, bool, error) {
	var p Payment
	err := s.pool.QueryRow(ctx, `
		SELECT id, reference, tier, amount_minor, currency, status, provider,
		       COALESCE(authorization_url,''), created_at
		FROM payments WHERE user_id = $1 AND idempotency_key = $2`, userID, key,
	).Scan(&p.ID, &p.Reference, &p.Tier, &p.AmountMinor, &p.Currency, &p.Status, &p.Provider,
		&p.AuthorizationURL, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, false, nil
	}
	if err != nil {
		return Payment{}, false, apperr.Internal(err)
	}
	return p, true, nil
}

func (s *Service) GetSubscription(ctx context.Context, userID uuid.UUID) (*Subscription, error) {
	var sub Subscription
	err := s.pool.QueryRow(ctx, `
		SELECT id, tier, status, provider, currency, price_minor, current_period_end, cancel_at_period_end
		FROM subscriptions
		WHERE user_id = $1 AND status IN ('active','trialing','past_due')
		  AND current_period_end > NOW()
		ORDER BY current_period_end DESC LIMIT 1`, userID,
	).Scan(&sub.ID, &sub.Tier, &sub.Status, &sub.Provider, &sub.Currency, &sub.PriceMinor,
		&sub.CurrentPeriodEnd, &sub.CancelAtPeriodEnd)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &sub, nil
}

// Cancel schedules cancellation at the end of the paid period. Access is not
// revoked immediately, which is the correct consumer expectation.
func (s *Service) Cancel(ctx context.Context, userID uuid.UUID) (Subscription, error) {
	var sub Subscription
	err := s.pool.QueryRow(ctx, `
		UPDATE subscriptions SET cancel_at_period_end = TRUE, updated_at = NOW()
		WHERE id = (
			SELECT id FROM subscriptions
			WHERE user_id = $1 AND status IN ('active','trialing','past_due')
			ORDER BY current_period_end DESC LIMIT 1
		)
		RETURNING id, tier, status, provider, currency, price_minor, current_period_end, cancel_at_period_end`,
		userID,
	).Scan(&sub.ID, &sub.Tier, &sub.Status, &sub.Provider, &sub.Currency, &sub.PriceMinor,
		&sub.CurrentPeriodEnd, &sub.CancelAtPeriodEnd)
	if errors.Is(err, pgx.ErrNoRows) {
		return Subscription{}, apperr.NotFound("no active membership to cancel")
	}
	if err != nil {
		return Subscription{}, apperr.Internal(err)
	}
	return sub, nil
}

// Restore reconciles a store receipt (Apple/Google) server-side before granting
// premium. It is idempotent: replaying the same receipt does not extend access.
func (s *Service) Restore(ctx context.Context, userID uuid.UUID, providerName, receipt string) (Subscription, error) {
	providerName = strings.ToLower(strings.TrimSpace(providerName))
	switch providerName {
	case "apple_iap", "google_play", "mock":
	default:
		return Subscription{}, apperr.Validation("invalid_provider", "provider must be apple_iap, google_play or mock")
	}
	receipt = strings.TrimSpace(receipt)
	if len(receipt) < 8 {
		return Subscription{}, apperr.Validation("invalid_receipt", "a valid store receipt is required")
	}
	verified, err := s.provider.VerifyReceipt(ctx, receipt)
	if err != nil {
		return Subscription{}, apperr.Wrap(apperr.KindValidation, "invalid_receipt", "receipt could not be verified", err)
	}
	subID := providerName + ":" + verified.CustomerRef

	var sub Subscription
	err = s.pool.QueryRow(ctx, `
		INSERT INTO subscriptions (user_id, tier, provider, provider_sub_id, status, currency,
		                           price_minor, current_period_end)
		VALUES ($1, 'preferred', $2, $3, 'active', 'USD', 0, $4)
		ON CONFLICT (provider_sub_id) DO UPDATE
		SET status = 'active', updated_at = NOW()
		RETURNING id, tier, status, provider, currency, price_minor, current_period_end, cancel_at_period_end`,
		userID, providerName, subID, verified.ExpiresAt,
	).Scan(&sub.ID, &sub.Tier, &sub.Status, &sub.Provider, &sub.Currency, &sub.PriceMinor,
		&sub.CurrentPeriodEnd, &sub.CancelAtPeriodEnd)
	if err != nil {
		return Subscription{}, apperr.Internal(err)
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target_type, target_id)
		VALUES ($1, 'payments.restored', 'subscription', $2)`, userID, sub.ID)
	return sub, nil
}

// WebhookSecret returns the configured shared secret for webhook verification.
func (s *Service) WebhookSecret() string {
	if s.cfg.PaystackWebhookSecret != "" {
		return s.cfg.PaystackWebhookSecret
	}
	return "mock-webhook-secret"
}

func SignWebhook(secret string, body []byte) string {
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

type webhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		ID        json.RawMessage `json:"id"`
		Reference string          `json:"reference"`
		Status    string          `json:"status"`
		Amount    *int64          `json:"amount"`
		Currency  string          `json:"currency"`
	} `json:"data"`
}

// HandleWebhook verifies the signature, records the event once, then applies the
// state transition. Replays within the retention window are inert.
func (s *Service) HandleWebhook(ctx context.Context, providerName string, body []byte, signature string) error {
	providerName = strings.ToLower(strings.TrimSpace(providerName))
	if providerName != "paystack" && providerName != "mock" {
		return apperr.Validation("invalid_provider", "unsupported webhook provider")
	}
	expected := SignWebhook(s.WebhookSecret(), body)
	if !hmac.Equal([]byte(strings.ToLower(strings.TrimSpace(signature))), []byte(expected)) {
		return apperr.Unauthorized("invalid webhook signature")
	}

	var payload webhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return apperr.Validation("invalid_payload", "webhook body is not valid JSON")
	}
	if payload.Event == "" {
		return apperr.Validation("invalid_payload", "webhook event is required")
	}

	eventKey := payload.Event + ":" + payload.Data.Reference + ":" + rawID(payload.Data.ID)
	sum := sha256.Sum256(body)
	if payload.Data.Reference == "" && len(payload.Data.ID) == 0 {
		eventKey = payload.Event + ":body:" + hex.EncodeToString(sum[:16])
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var eventID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO webhook_events (provider, event_key, payload)
			VALUES ($1, $2, $3)
			ON CONFLICT (provider, event_key) DO NOTHING
			RETURNING id`, providerName, eventKey, body).Scan(&eventID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // already processed
		}
		if err != nil {
			return apperr.Internal(err)
		}

		if err := s.applyEvent(ctx, tx, providerName, &payload); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE webhook_events SET processed_at = NOW() WHERE id = $1`, eventID); err != nil {
			return apperr.Internal(err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) applyEvent(ctx context.Context, tx pgx.Tx, providerName string, p *webhookPayload) error {
	ref := p.Data.Reference
	switch p.Event {
	case "charge.success":
		var id, userID uuid.UUID
		var tier, currency string
		var amount int64
		var status string
		err := tx.QueryRow(ctx, `
			SELECT id, user_id, tier, currency, amount_minor, status
			FROM payments WHERE reference = $1 FOR UPDATE`, ref,
		).Scan(&id, &userID, &tier, &currency, &amount, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // not our payment; record and move on
		}
		if err != nil {
			return apperr.Internal(err)
		}
		if status == "pending" {
			if _, err := tx.Exec(ctx, `
				UPDATE payments SET status = 'succeeded', updated_at = NOW() WHERE id = $1`, id); err != nil {
				return apperr.Internal(err)
			}
		}
		if status == "refunded" {
			return nil
		}
		subID := providerName + ":" + ref
		if _, err := tx.Exec(ctx, `
			INSERT INTO subscriptions (user_id, tier, provider, provider_sub_id, status, currency,
			                           price_minor, current_period_end)
			VALUES ($1, $2, $3, $4, 'active', $5, $6, NOW() + interval '30 days')
			ON CONFLICT (provider_sub_id) DO UPDATE
			SET status = 'active', tier = EXCLUDED.tier, currency = EXCLUDED.currency,
			    price_minor = EXCLUDED.price_minor,
			    current_period_end = CASE WHEN subscriptions.current_period_end < NOW()
			                              THEN EXCLUDED.current_period_end
			                              ELSE subscriptions.current_period_end END,
			    updated_at = NOW()`,
			userID, tier, providerName, subID, currency, amount); err != nil {
			return apperr.Internal(err)
		}
		return nil

	case "charge.failed", "invoice.payment_failed":
		if _, err := tx.Exec(ctx, `
			UPDATE payments SET status = 'failed', updated_at = NOW()
			WHERE reference = $1 AND status = 'pending'`, ref); err != nil {
			return apperr.Internal(err)
		}
		if p.Event == "invoice.payment_failed" && ref != "" {
			if _, err := tx.Exec(ctx, `
				UPDATE subscriptions SET status = 'past_due', updated_at = NOW()
				WHERE provider_sub_id = $1`, providerName+":"+ref); err != nil {
				return apperr.Internal(err)
			}
		}
		return nil

	case "refund.processed", "charge.refund":
		if _, err := tx.Exec(ctx, `
			UPDATE payments SET status = 'refunded', updated_at = NOW()
			WHERE reference = $1 AND status = 'succeeded'`, ref); err != nil {
			return apperr.Internal(err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE subscriptions
			SET status = 'canceled', current_period_end = NOW(), updated_at = NOW()
			WHERE provider_sub_id = $1`, providerName+":"+ref); err != nil {
			return apperr.Internal(err)
		}
		return nil

	case "subscription.disable", "subscription.not_renew":
		if _, err := tx.Exec(ctx, `
			UPDATE subscriptions SET status = 'canceled', updated_at = NOW()
			WHERE provider_sub_id = $1`, providerName+":"+ref); err != nil {
			return apperr.Internal(err)
		}
		return nil
	default:
		// Unknown events are recorded for audit but not acted upon.
		return nil
	}
}

func rawID(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return string(raw)
}

