package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	accountpkg "elira/internal/account"
	"elira/internal/auth"
	"elira/internal/config"
	"elira/internal/discovery"
	"elira/internal/httpapi"
	"elira/internal/matching"
	"elira/internal/media"
	"elira/internal/messaging"
	"elira/internal/notify"
	"elira/internal/payments"
	"elira/internal/platform/db"
	"elira/internal/platform/metrics"
	"elira/internal/platform/presence"
	"elira/internal/platform/ratelimit"
	"elira/internal/platform/token"
	"elira/internal/profile"
	"elira/internal/safety"
	"elira/internal/verification"
	"elira/internal/ws"
)

var (
	migrateOnce sync.Once
	migrateErr  error
)

type env struct {
	t    *testing.T
	Pool *pgxpool.Pool
	Srv  *httptest.Server
	Cfg  *config.Config
	Hub  *ws.Hub
	Account *accountpkg.Service
}

func testConfig() *config.Config {
	return &config.Config{
		Env:           "test",
		HTTPAddr:      ":0",
		PublicBaseURL: "http://localhost:8080",
		JWTKeys:       [][]byte{[]byte("test-signing-key-0123456789abcdef")},
		AccessTokenTTL: 15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		PaymentProvider: "mock",
		PaystackWebhookSecret: "test-webhook-secret",
		AdminToken:     "test-admin",
		EvidenceKey:    []byte("test-evidence-key-0123456789"),
		ReportSLA: map[string]time.Duration{
			"critical": time.Hour,
			"high":     4 * time.Hour,
			"normal":   24 * time.Hour,
		},
		Prices: config.Prices{
			CuratedUSD: 2900, PreferredUSD: 5900,
			CuratedNGN: 2500000, PreferredNGN: 5000000,
		},
		RateAuthPerMin:  100000,
		RateWritePerMin: 100000,
		RateReadPerMin:  100000,
	}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration tests")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	migrateOnce.Do(func() { migrateErr = db.Migrate(ctx, pool) })
	if migrateErr != nil {
		pool.Close()
		t.Fatalf("migrate: %v", migrateErr)
	}
	if _, err := pool.Exec(ctx, `
		TRUNCATE TABLE audit_logs, outbox_events, webhook_events, users CASCADE`); err != nil {
		pool.Close()
		t.Fatalf("truncate: %v", err)
	}

	cfg := testConfig()
	tokens, err := token.NewManager(cfg.JWTKeys, cfg.AccessTokenTTL)
	if err != nil {
		t.Fatal(err)
	}
	mediaSvc, err := media.New(t.TempDir(), "http://localhost:8080")
	if err != nil {
		t.Fatalf("media: %v", err)
	}

	pres := presence.NewMemory()
	hub := ws.NewHub(pres)
	deps := httpapi.Deps{
		Cfg:          cfg,
		Pool:         pool,
		Tokens:       tokens,
		Limiter:      ratelimit.NewMemory(),
		Presence:     pres,
		Metrics:      metrics.New(),
		Media:        mediaSvc,
		Notify:       notify.NewService(pool),
		Hub:          hub,
		Auth:         auth.NewService(pool, tokens, cfg.RefreshTokenTTL),
		Profiles:     profile.NewService(pool),
		Discovery:    discovery.NewService(pool, pres),
		Matching:     matching.NewService(pool, 24*time.Hour),
		Messaging:    messaging.NewService(pool),
		Safety:       safety.NewService(pool, cfg.EvidenceKey, cfg.ReportSLA),
		Verification: verification.NewService(pool),
		Payments:     payments.NewService(pool, cfg, &payments.MockProvider{BaseURL: cfg.PublicBaseURL}),
		Account:      accountpkg.NewServiceWithExports(pool, filepath.Join(t.TempDir(), "exports")),
	}
	srv := httptest.NewServer(httpapi.New(deps))
	e := &env{t: t, Pool: pool, Srv: srv, Cfg: cfg, Hub: hub, Account: deps.Account}
	t.Cleanup(func() {
		srv.Close()
		pool.Close()
	})
	return e
}

type requestOpts struct {
	token  string
	device string
	header map[string]string
	raw    []byte
}

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
}

func (e *env) do(method, path string, body any, opts requestOpts) resp {
	e.t.Helper()
	var reader io.Reader
	if opts.raw != nil {
		reader = bytes.NewReader(opts.raw)
	} else if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.Srv.URL+path, reader)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if body != nil || opts.raw != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if opts.token != "" {
		req.Header.Set("Authorization", "Bearer "+opts.token)
	}
	if opts.device != "" {
		req.Header.Set("X-Device-ID", opts.device)
	}
	for k, v := range opts.header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw}
	if len(raw) > 0 && res.Header.Get("Content-Type") != "" &&
		bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		_ = json.Unmarshal(raw, &out.Body)
	}
	return out
}

func (e *env) mustStatus(r resp, want int, what string) {
	e.t.Helper()
	if r.Status != want {
		e.t.Fatalf("%s: want status %d, got %d: %s", what, want, r.Status, string(r.Raw))
	}
}

func (e *env) post(path string, body any, token, device string) resp {
	return e.do(http.MethodPost, path, body, requestOpts{token: token, device: device})
}
func (e *env) get(path, token string) resp {
	return e.do(http.MethodGet, path, nil, requestOpts{token: token})
}

type account struct {
	ID           string
	Access       string
	Refresh      string
	Device       string
	Email        string
	Conversation string
}

func (e *env) register(email string) account {
	e.t.Helper()
	device := "device-" + email
	r := e.post("/v1/auth/register", map[string]any{
		"email":     email,
		"password":  "correct-horse-battery",
		"birthdate": "1996-04-12",
	}, "", device)
	e.mustStatus(r, http.StatusCreated, "register "+email)
	user := r.Body["user"].(map[string]any)
	toks := r.Body["tokens"].(map[string]any)
	return account{
		ID:      user["id"].(string),
		Access:  toks["access_token"].(string),
		Refresh: toks["refresh_token"].(string),
		Device:  device,
		Email:   email,
	}
}

func (e *env) setProfile(a account, name string, lat, lng float64, city string) {
	e.t.Helper()
	r := e.do(http.MethodPut, "/v1/profile", map[string]any{
		"display_name": name,
		"gender":       "woman",
		"intent":       "long_term",
		"bio":          "Architect. Sunday markets, natural wine, long walks.",
		"city":         city,
		"lat":          lat,
		"lng":          lng,
		"interests":    []string{"architecture", "wine", "philosophy"},
		"photo_urls":   []string{"https://cdn.example/" + name + ".jpg"},
	}, requestOpts{token: a.Access, device: a.Device})
	e.mustStatus(r, http.StatusOK, "set profile "+name)
}

func (e *env) verify(a account) {
	e.t.Helper()
	r := e.post("/v1/verification/submit", map[string]any{
		"selfie_key": "private/selfie/" + a.ID,
		"id_doc_key": "private/id/" + a.ID,
	}, a.Access, a.Device)
	e.mustStatus(r, http.StatusAccepted, "submit verification")

	q := e.do(http.MethodGet, "/v1/admin/verification/queue", nil,
		requestOpts{header: map[string]string{"X-Admin-Token": "test-admin"}})
	e.mustStatus(q, http.StatusOK, "verification queue")
	data := q.Body["data"].([]any)
	if len(data) == 0 {
		e.t.Fatal("verification queue empty")
	}
	id := data[0].(map[string]any)["id"].(string)
	d := e.do(http.MethodPost, "/v1/admin/verification/"+id+"/decision",
		map[string]any{"approve": true}, requestOpts{header: map[string]string{"X-Admin-Token": "test-admin"}})
	e.mustStatus(d, http.StatusOK, "decide verification")
}

func (e *env) like(from, to account, key string) resp {
	e.t.Helper()
	return e.post("/v1/interactions", map[string]any{
		"target_id":       to.ID,
		"action":          "like",
		"idempotency_key": key,
	}, from.Access, from.Device)
}

func (e *env) mutualMatch(a, b account) string {
	e.t.Helper()
	e.setProfile(a, "Amara", 6.5244, 3.3792, "Lagos")
	e.setProfile(b, "Marceau", 6.5310, 3.3800, "Lagos")
	e.verify(a)
	e.verify(b)
	r := e.like(a, b, "idem-aaaa-0001")
	e.mustStatus(r, http.StatusOK, "first like")
	r2 := e.like(b, a, "idem-bbbb-0001")
	e.mustStatus(r2, http.StatusCreated, "mutual like")
	matched, _ := r2.Body["matched"].(bool)
	if !matched {
		e.t.Fatalf("expected match, got %s", string(r2.Raw))
	}
	return r2.Body["conversation_id"].(string)
}

func (e *env) sign(body []byte) string {
	return payments.SignWebhook(e.Cfg.PaystackWebhookSecret, body)
}

func (e *env) sendWebhook(provider string, payload map[string]any) resp {
	raw, _ := json.Marshal(payload)
	sig := e.sign(raw)
	return e.do(http.MethodPost, "/v1/payments/webhook/"+provider, nil, requestOpts{
		raw:    raw,
		header: map[string]string{"X-Paystack-Signature": sig},
	})
}

func mustString(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

func mustFloat(m map[string]any, key string) float64 {
	v, _ := m[key].(float64)
	return v
}

func mustSlice(m map[string]any, key string) []any {
	v, _ := m[key].([]any)
	return v
}

func ptrTime(t time.Time) *time.Time { return &t }

func fmtErr(format string, args ...any) string { return fmt.Sprintf(format, args...) }
