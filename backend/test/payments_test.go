package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPaymentsWebhookStateMachine(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.register("billing@example.com")

	co := e.post("/v1/payments/checkout", map[string]any{
		"tier": "preferred", "currency": "NGN", "idempotency_key": "billing-key-0001",
	}, a.Access, a.Device)
	e.mustStatus(co, http.StatusCreated, "checkout")
	payment := co.Body["payment"].(map[string]any)
	ref := mustString(payment, "reference")
	if mustFloat(payment, "amount_minor") != 5000000 || mustString(payment, "currency") != "NGN" {
		t.Fatalf("unexpected price: %v", payment)
	}

	// Invalid signature is rejected before any state change.
	raw, _ := json.Marshal(map[string]any{
		"event": "charge.success", "data": map[string]any{"id": "evt_bad", "reference": ref},
	})
	bad := e.do(http.MethodPost, "/v1/payments/webhook/mock", nil, requestOpts{
		raw:    raw,
		header: map[string]string{"X-Paystack-Signature": "deadbeef"},
	})
	e.mustStatus(bad, http.StatusUnauthorized, "bad signature")

	// A successful charge activates membership.
	e.mustStatus(e.sendWebhook("mock", map[string]any{
		"event": "charge.success",
		"data":  map[string]any{"id": "evt_pay_1", "reference": ref, "status": "success"},
	}), http.StatusOK, "charge success")

	sub := e.get("/v1/payments/subscription", a.Access)
	e.mustStatus(sub, http.StatusOK, "subscription")
	subObj := sub.Body["subscription"].(map[string]any)
	if subObj["tier"] != "preferred" || subObj["status"] != "active" {
		t.Fatalf("expected active preferred: %s", string(sub.Raw))
	}

	// The same webhook replayed (same event id) is inert.
	e.mustStatus(e.sendWebhook("mock", map[string]any{
		"event": "charge.success",
		"data":  map[string]any{"id": "evt_pay_1", "reference": ref},
	}), http.StatusOK, "replay")

	// A distinct event for the same charge does not create a second subscription.
	e.mustStatus(e.sendWebhook("mock", map[string]any{
		"event": "charge.success",
		"data":  map[string]any{"id": "evt_pay_2", "reference": ref},
	}), http.StatusOK, "second event")

	var subCount int
	if err := e.Pool.QueryRow(ctx, `SELECT count(*) FROM subscriptions WHERE user_id = $1`, a.ID).Scan(&subCount); err != nil {
		t.Fatal(err)
	}
	if subCount != 1 {
		t.Fatalf("expected one subscription, got %d", subCount)
	}

	// A declined charge marks its own payment failed and leaves membership alone.
	co2 := e.post("/v1/payments/checkout", map[string]any{
		"tier": "curated", "currency": "USD", "idempotency_key": "billing-key-0002",
	}, a.Access, a.Device)
	e.mustStatus(co2, http.StatusCreated, "second checkout")
	ref2 := mustString(co2.Body["payment"].(map[string]any), "reference")
	e.mustStatus(e.sendWebhook("mock", map[string]any{
		"event": "charge.failed",
		"data":  map[string]any{"id": "evt_fail_1", "reference": ref2},
	}), http.StatusOK, "charge failed")
	var failedStatus string
	if err := e.Pool.QueryRow(ctx, `SELECT status FROM payments WHERE reference = $1`, ref2).Scan(&failedStatus); err != nil {
		t.Fatal(err)
	}
	if failedStatus != "failed" {
		t.Fatalf("expected failed payment, got %q", failedStatus)
	}
	stillActive := e.get("/v1/payments/subscription", a.Access)
	e.mustStatus(stillActive, http.StatusOK, "subscription after decline")
	if stillActive.Body["subscription"] == nil {
		t.Fatal("declined secondary charge must not revoke existing premium")
	}

	// A refund revokes access immediately.
	e.mustStatus(e.sendWebhook("mock", map[string]any{
		"event": "refund.processed",
		"data":  map[string]any{"id": "evt_refund_1", "reference": ref},
	}), http.StatusOK, "refund")
	afterRefund := e.get("/v1/payments/subscription", a.Access)
	e.mustStatus(afterRefund, http.StatusOK, "subscription after refund")
	if afterRefund.Body["subscription"] != nil {
		t.Fatalf("refund must revoke premium: %s", string(afterRefund.Raw))
	}
	var payStatus string
	if err := e.Pool.QueryRow(ctx, `SELECT status FROM payments WHERE reference = $1`, ref).Scan(&payStatus); err != nil {
		t.Fatal(err)
	}
	if payStatus != "refunded" {
		t.Fatalf("expected refunded payment, got %q", payStatus)
	}

	// Restore reconciles a store receipt server-side and is idempotent.
	restore := e.post("/v1/payments/restore", map[string]any{
		"provider": "mock", "receipt": "store-receipt-abcdefg",
	}, a.Access, a.Device)
	e.mustStatus(restore, http.StatusOK, "restore")
	restored := restore.Body["subscription"].(map[string]any)
	if restored["status"] != "active" {
		t.Fatalf("expected active restore: %v", restored)
	}
	again := e.post("/v1/payments/restore", map[string]any{
		"provider": "mock", "receipt": "store-receipt-abcdefg",
	}, a.Access, a.Device)
	e.mustStatus(again, http.StatusOK, "restore replay")
	if again.Body["subscription"].(map[string]any)["id"] != restored["id"] {
		t.Fatal("restore replay created a second subscription")
	}

	// Cancel schedules end-of-period cancellation without immediate loss of access.
	cancel := e.post("/v1/payments/cancel", nil, a.Access, a.Device)
	e.mustStatus(cancel, http.StatusOK, "cancel")
	if cancel.Body["subscription"].(map[string]any)["cancel_at_period_end"] != true {
		t.Fatalf("expected cancel_at_period_end: %s", string(cancel.Raw))
	}
}
