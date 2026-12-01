package integration

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestVerticalSlice proves the full product path end to end against a real
// Postgres instance: signup, verification, discovery, like, match, messaging,
// payment webhook, and the safety path.
func TestVerticalSlice(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	amara := e.register("amara@example.com")
	marceau := e.register("marceau@example.com")

	e.setProfile(amara, "Amara", 6.5244, 3.3792, "Lagos")
	e.setProfile(marceau, "Marceau", 6.5310, 3.3800, "Lagos")

	// Verification requires human review and promotes the trust tier.
	e.verify(amara)
	e.verify(marceau)
	var tier string
	if err := e.Pool.QueryRow(ctx, `SELECT verification_tier FROM users WHERE id = $1`, amara.ID).Scan(&tier); err != nil {
		t.Fatal(err)
	}
	if tier != "id" {
		t.Fatalf("expected id verification tier, got %q", tier)
	}

	// Discovery returns the other profile with distance and verification.
	d := e.get("/v1/discovery?radius_km=25&min_age=18&max_age=45", amara.Access)
	e.mustStatus(d, http.StatusOK, "discovery")
	cards := mustSlice(d.Body, "data")
	if len(cards) == 0 {
		t.Fatalf("expected discovery results, got %s", string(d.Raw))
	}
	found := false
	for _, c := range cards {
		card := c.(map[string]any)
		if card["user_id"] == marceau.ID {
			found = true
			if card["verified"] != true {
				t.Error("expected verified card")
			}
			if mustFloat(card, "distance_km") <= 0 {
				t.Error("expected non-zero distance")
			}
		}
	}
	if !found {
		t.Fatalf("marceau missing from discovery: %s", string(d.Raw))
	}

	// A one-sided like is recorded but creates no match.
	r := e.like(amara, marceau, "like-amara-0001")
	e.mustStatus(r, http.StatusOK, "one sided like")
	if r.Body["matched"] == true {
		t.Fatal("one sided like must not match")
	}

	// Replaying the same idempotency key returns the recorded result.
	rReplay := e.like(amara, marceau, "like-amara-0001")
	e.mustStatus(rReplay, http.StatusOK, "like replay")
	if rReplay.Body["interaction_id"] != r.Body["interaction_id"] {
		t.Fatal("idempotent replay returned a different interaction")
	}

	// The reciprocal like creates match + conversation atomically.
	r2 := e.like(marceau, amara, "like-marceau-0001")
	e.mustStatus(r2, http.StatusCreated, "mutual like")
	convID := mustString(r2.Body, "conversation_id")
	if convID == "" {
		t.Fatalf("expected conversation id: %s", string(r2.Raw))
	}

	matches := e.get("/v1/matches", amara.Access)
	e.mustStatus(matches, http.StatusOK, "matches")
	if len(mustSlice(matches.Body, "data")) != 1 {
		t.Fatalf("expected 1 match: %s", string(matches.Raw))
	}

	convs := e.get("/v1/conversations", amara.Access)
	e.mustStatus(convs, http.StatusOK, "conversations")
	if len(mustSlice(convs.Body, "data")) != 1 {
		t.Fatalf("expected 1 conversation: %s", string(convs.Raw))
	}

	// First message: server assigns seq 1.
	send := e.post("/v1/conversations/"+convID+"/messages", map[string]any{
		"client_msg_id": "client-msg-000001",
		"content_type":  "text",
		"body":          "I also spend Sundays at the market. Which one?",
	}, amara.Access, amara.Device)
	e.mustStatus(send, http.StatusCreated, "send message")
	msg := send.Body["message"].(map[string]any)
	if mustFloat(msg, "seq") != 1 {
		t.Fatalf("expected seq 1: %v", msg)
	}

	// Sync recovers the message for the recipient.
	syncB := e.get("/v1/messages/sync?conversation_id="+convID+"&after_seq=0", marceau.Access)
	e.mustStatus(syncB, http.StatusOK, "sync")
	if got := len(mustSlice(syncB.Body, "messages")); got != 1 {
		t.Fatalf("expected 1 synced message, got %d", got)
	}

	// Reply: seq 2, and incremental sync returns only the delta.
	reply := e.post("/v1/conversations/"+convID+"/messages", map[string]any{
		"client_msg_id": "client-msg-000002",
		"body":          "Lekki Sunday market. The one with the good bread.",
	}, marceau.Access, marceau.Device)
	e.mustStatus(reply, http.StatusCreated, "reply")
	delta := e.get("/v1/messages/sync?conversation_id="+convID+"&after_seq=1", amara.Access)
	e.mustStatus(delta, http.StatusOK, "delta sync")
	msgs := mustSlice(delta.Body, "messages")
	if len(msgs) != 1 || mustFloat(msgs[0].(map[string]any), "seq") != 2 {
		t.Fatalf("expected only seq 2: %s", string(delta.Raw))
	}

	// Checkout revalidates price server-side and is idempotent.
	subBefore := e.get("/v1/payments/subscription", amara.Access)
	e.mustStatus(subBefore, http.StatusOK, "subscription before")
	if subBefore.Body["subscription"] != nil {
		t.Fatal("expected no subscription before payment")
	}

	co := e.post("/v1/payments/checkout", map[string]any{
		"tier": "curated", "currency": "USD", "idempotency_key": "checkout-key-0001",
	}, amara.Access, amara.Device)
	e.mustStatus(co, http.StatusCreated, "checkout")
	payment := co.Body["payment"].(map[string]any)
	if mustFloat(payment, "amount_minor") != 2900 {
		t.Fatalf("expected $29.00, got %v", payment["amount_minor"])
	}
	reference := mustString(payment, "reference")

	co2 := e.post("/v1/payments/checkout", map[string]any{
		"tier": "curated", "currency": "USD", "idempotency_key": "checkout-key-0001",
	}, amara.Access, amara.Device)
	e.mustStatus(co2, http.StatusCreated, "checkout replay")
	if mustString(co2.Body["payment"].(map[string]any), "reference") != reference {
		t.Fatal("checkout replay created a new payment")
	}

	wh := e.sendWebhook("mock", map[string]any{
		"event": "charge.success",
		"data":  map[string]any{"id": "evt_1001", "reference": reference, "status": "success"},
	})
	e.mustStatus(wh, http.StatusOK, "webhook")

	sub := e.get("/v1/payments/subscription", amara.Access)
	e.mustStatus(sub, http.StatusOK, "subscription after")
	subObj, _ := sub.Body["subscription"].(map[string]any)
	if subObj == nil || subObj["tier"] != "curated" || subObj["status"] != "active" {
		t.Fatalf("expected active curated subscription: %s", string(sub.Raw))
	}

	// Duplicate webhook must not double-charge or duplicate the subscription.
	e.mustStatus(e.sendWebhook("mock", map[string]any{
		"event": "charge.success",
		"data":  map[string]any{"id": "evt_1001", "reference": reference},
	}), http.StatusOK, "duplicate webhook")

	var paymentCount, subCount int
	if err := e.Pool.QueryRow(ctx, `SELECT count(*) FROM payments WHERE user_id = $1`, amara.ID).Scan(&paymentCount); err != nil {
		t.Fatal(err)
	}
	if err := e.Pool.QueryRow(ctx, `SELECT count(*) FROM subscriptions WHERE user_id = $1`, amara.ID).Scan(&subCount); err != nil {
		t.Fatal(err)
	}
	if paymentCount != 1 || subCount != 1 {
		t.Fatalf("duplicate handling broken: payments=%d subscriptions=%d", paymentCount, subCount)
	}

	// Safety: report captures evidence, severs contact, and enforces an SLA.
	report := e.post("/v1/safety/report", map[string]any{
		"reported_id":       marceau.ID,
		"reason":            "harassment",
		"notes":             "Repeated unwanted messages after I asked to stop.",
		"include_evidence":  true,
		"conversation_id":   convID,
	}, amara.Access, amara.Device)
	e.mustStatus(report, http.StatusCreated, "report")
	rep := report.Body["report"].(map[string]any)
	if rep["severity"] != "high" {
		t.Fatalf("expected high severity, got %v", rep["severity"])
	}
	if rep["evidence_included"] != true {
		t.Fatal("expected encrypted evidence to be captured")
	}
	sla, err := time.Parse(time.RFC3339, rep["sla_deadline"].(string))
	if err != nil {
		t.Fatalf("sla parse: %v", err)
	}
	if until := time.Until(sla); until > 5*time.Hour || until < 3*time.Hour {
		t.Fatalf("expected ~4h SLA, got %v", until)
	}

	// Reporting blocks immediately: the match disappears for both sides.
	afterReport := e.get("/v1/matches", amara.Access)
	e.mustStatus(afterReport, http.StatusOK, "matches after report")
	if len(mustSlice(afterReport.Body, "data")) != 0 {
		t.Fatalf("expected match severed after report: %s", string(afterReport.Raw))
	}
	blocked := e.get("/v1/safety/blocked", amara.Access)
	e.mustStatus(blocked, http.StatusOK, "blocked list")
	if len(mustSlice(blocked.Body, "data")) != 1 {
		t.Fatalf("expected blocked user: %s", string(blocked.Raw))
	}
	bDiscovery := e.get("/v1/discovery", marceau.Access)
	e.mustStatus(bDiscovery, http.StatusOK, "discovery after block")
	for _, c := range mustSlice(bDiscovery.Body, "data") {
		if c.(map[string]any)["user_id"] == amara.ID {
			t.Fatal("blocked profile leaked into discovery")
		}
	}

	// Lifecycle: export, pause, resume, delete with cooling-off.
	ex := e.post("/v1/account/export", nil, amara.Access, amara.Device)
	e.mustStatus(ex, http.StatusAccepted, "export")
	e.mustStatus(e.post("/v1/account/pause", nil, amara.Access, amara.Device), http.StatusNoContent, "pause")
	e.mustStatus(e.post("/v1/account/resume", nil, amara.Access, amara.Device), http.StatusNoContent, "resume")
	del := e.do(http.MethodDelete, "/v1/account", map[string]any{"password": "correct-horse-battery"},
		requestOpts{token: amara.Access, device: amara.Device})
	e.mustStatus(del, http.StatusAccepted, "delete")

	// Deleted accounts can no longer authenticate.
	login := e.post("/v1/auth/login", map[string]any{
		"email": amara.Email, "password": "correct-horse-battery",
	}, "", amara.Device)
	if login.Status != http.StatusForbidden {
		t.Fatalf("expected deleted account login to be forbidden, got %d: %s", login.Status, string(login.Raw))
	}
}
