package integration

import (
	"context"
	"net/http"
	"testing"
)

// TestModerationBan proves the moderator path: queue ordering, a ban decision,
// immediate exclusion from matching/messaging, and an audit trail.
func TestModerationBan(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	amara := e.register("mod.amara@example.com")
	marceau := e.register("mod.marceau@example.com")
	convID := e.mutualMatch(amara, marceau)

	report := e.post("/v1/safety/report", map[string]any{
		"reported_id":      marceau.ID,
		"reason":           "threat",
		"notes":            "Credible threat after I asked them to stop.",
		"include_evidence": true,
		"conversation_id":  convID,
	}, amara.Access, amara.Device)
	e.mustStatus(report, http.StatusCreated, "report")
	reportID := mustString(report.Body["report"].(map[string]any), "id")

	adminHeaders := map[string]string{"X-Admin-Token": "test-admin"}
	queue := e.do(http.MethodGet, "/v1/admin/reports?status=pending", nil, requestOpts{header: adminHeaders})
	e.mustStatus(queue, http.StatusOK, "admin queue")
	items := mustSlice(queue.Body, "data")
	if len(items) != 1 {
		t.Fatalf("expected 1 pending report, got %d: %s", len(items), string(queue.Raw))
	}
	first := items[0].(map[string]any)
	if first["severity"] != "critical" || first["evidence_included"] != true {
		t.Fatalf("unexpected queue item: %v", first)
	}
	if first["reported_name"] != "Marceau" {
		t.Fatalf("expected reported display name, got %v", first["reported_name"])
	}

	decision := e.do(http.MethodPost, "/v1/admin/reports/"+reportID+"/decision",
		map[string]any{"action": "ban", "reason": "Credible threat; evidence reviewed."},
		requestOpts{header: adminHeaders})
	e.mustStatus(decision, http.StatusOK, "ban decision")
	decided := decision.Body["report"].(map[string]any)
	if decided["status"] != "resolved" || decided["decision"] != "ban" || decided["reported_status"] != "banned" {
		t.Fatalf("unexpected decision result: %v", decided)
	}

	// A second decision on the same report is a conflict.
	again := e.do(http.MethodPost, "/v1/admin/reports/"+reportID+"/decision",
		map[string]any{"action": "dismiss"},
		requestOpts{header: adminHeaders})
	e.mustStatus(again, http.StatusConflict, "double decision")

	// Banned members cannot sign in.
	login := e.post("/v1/auth/login", map[string]any{
		"email": marceau.Email, "password": "correct-horse-battery",
	}, "", marceau.Device)
	e.mustStatus(login, http.StatusForbidden, "banned login")

	// The match disappears and messaging is closed for the remaining member.
	matches := e.get("/v1/matches", amara.Access)
	e.mustStatus(matches, http.StatusOK, "matches after ban")
	if len(mustSlice(matches.Body, "data")) != 0 {
		t.Fatalf("expected no matches after ban: %s", string(matches.Raw))
	}
	send := e.post("/v1/conversations/"+convID+"/messages", map[string]any{
		"client_msg_id": "after-ban-0001",
		"body":          "Are you still there?",
	}, amara.Access, amara.Device)
	if send.Status != http.StatusNotFound && send.Status != http.StatusForbidden {
		t.Fatalf("expected messaging to close, got %d: %s", send.Status, string(send.Raw))
	}

	// Audit trail exists.
	var audits int
	if err := e.Pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE action = 'safety.report_decided'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("expected 1 moderation audit row, got %d", audits)
	}

	// The pending queue is empty and the report is visible under 'all'.
	pending := e.do(http.MethodGet, "/v1/admin/reports?status=pending", nil, requestOpts{header: adminHeaders})
	e.mustStatus(pending, http.StatusOK, "pending after ban")
	if len(mustSlice(pending.Body, "data")) != 0 {
		t.Fatal("expected empty pending queue")
	}
	all := e.do(http.MethodGet, "/v1/admin/reports?status=all", nil, requestOpts{header: adminHeaders})
	e.mustStatus(all, http.StatusOK, "all reports")
	if len(mustSlice(all.Body, "data")) != 1 {
		t.Fatalf("expected the resolved report under 'all': %s", string(all.Raw))
	}
}
