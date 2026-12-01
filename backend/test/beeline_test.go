package integration

import (
	"net/http"
	"testing"
	"time"
)

func TestBeelineRevealsAdmirers(t *testing.T) {
	e := newEnv(t)
	amara := e.register("beeline.amara@example.com")
	marceau := e.register("beeline.marceau@example.com")
	ife := e.register("beeline.ife@example.com")

	e.setProfile(amara, "Amara", 6.5244, 3.3792, "Lagos")
	e.setProfile(marceau, "Marceau", 6.5310, 3.3800, "Lagos")
	e.setProfile(ife, "Ife", 6.5160, 3.3710, "Lagos")

	// Two admirers express interest; one attaches a note.
	first := e.post("/v1/interactions", map[string]any{
		"target_id":       marceau.ID,
		"action":          "like",
		"note":            "The Leica detail caught me.",
		"idempotency_key": "beeline-like-0001",
	}, amara.Access, amara.Device)
	e.mustStatus(first, http.StatusOK, "amara likes marceau")

	second := e.post("/v1/interactions", map[string]any{
		"target_id":       marceau.ID,
		"action":          "super_like",
		"idempotency_key": "beeline-like-0002",
	}, ife.Access, ife.Device)
	e.mustStatus(second, http.StatusOK, "ife super likes marceau")

	beeline := e.get("/v1/beeline", marceau.Access)
	e.mustStatus(beeline, http.StatusOK, "beeline")
	if count := mustFloat(beeline.Body, "count"); count != 2 {
		t.Fatalf("expected 2 admirers, got %v: %s", count, string(beeline.Raw))
	}
	items := mustSlice(beeline.Body, "data")
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	byUser := map[string]map[string]any{}
	for _, raw := range items {
		item := raw.(map[string]any)
		byUser[mustString(item, "user_id")] = item
	}
	amaraItem := byUser[amara.ID]
	if amaraItem == nil {
		t.Fatal("amara missing from beeline")
	}
	if mustString(amaraItem, "note") != "The Leica detail caught me." {
		t.Fatalf("note lost: %v", amaraItem)
	}
	if amaraItem["display_name"] != "Amara" || amaraItem["super_like"] == true {
		t.Fatalf("unexpected admirer payload: %v", amaraItem)
	}
	if ifeItem := byUser[ife.ID]; ifeItem == nil || ifeItem["super_like"] != true {
		t.Fatalf("super like not flagged: %v", ifeItem)
	}

	// Responding to an admirer removes them from the beeline.
	pass := e.post("/v1/interactions", map[string]any{
		"target_id":       amara.ID,
		"action":          "pass",
		"idempotency_key": "beeline-pass-0001",
	}, marceau.Access, marceau.Device)
	e.mustStatus(pass, http.StatusOK, "marceau passes amara")

	afterPass := e.get("/v1/beeline", marceau.Access)
	e.mustStatus(afterPass, http.StatusOK, "beeline after pass")
	if count := mustFloat(afterPass.Body, "count"); count != 1 {
		t.Fatalf("expected 1 remaining admirer, got %v", count)
	}

	// Blocking removes the remaining admirer immediately.
	block := e.post("/v1/safety/block", map[string]any{"user_id": ife.ID}, marceau.Access, marceau.Device)
	e.mustStatus(block, http.StatusNoContent, "block admirer")

	afterBlock := e.get("/v1/beeline", marceau.Access)
	e.mustStatus(afterBlock, http.StatusOK, "beeline after block")
	if count := mustFloat(afterBlock.Body, "count"); count != 0 {
		t.Fatalf("expected empty beeline after block, got %v", count)
	}
}

func TestMatchWindowIsTwentyFourHours(t *testing.T) {
	e := newEnv(t)
	amara := e.register("window.amara@example.com")
	marceau := e.register("window.marceau@example.com")
	e.mutualMatch(amara, marceau)

	matches := e.get("/v1/matches", amara.Access)
	e.mustStatus(matches, http.StatusOK, "matches")
	items := mustSlice(matches.Body, "data")
	if len(items) != 1 {
		t.Fatalf("expected one match: %s", string(matches.Raw))
	}
	m := items[0].(map[string]any)
	matchedAt, err := time.Parse(time.RFC3339, mustString(m, "matched_at"))
	if err != nil {
		t.Fatal(err)
	}
	expiresAt, err := time.Parse(time.RFC3339, mustString(m, "expires_at"))
	if err != nil {
		t.Fatal(err)
	}
	window := expiresAt.Sub(matchedAt)
	if window < 23*time.Hour || window > 25*time.Hour {
		t.Fatalf("expected a 24-hour window, got %v", window)
	}
}
