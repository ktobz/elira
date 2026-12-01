package payments

import (
	"testing"
	"time"

	"elira/internal/config"
)

func testCfg() *config.Config {
	return &config.Config{
		Prices: config.Prices{CuratedUSD: 2900, PreferredUSD: 5900, CuratedNGN: 2500000, PreferredNGN: 5000000},
	}
}

func TestPriceFor(t *testing.T) {
	s := NewService(nil, testCfg(), &MockProvider{})
	cases := []struct {
		tier, currency string
		want           int64
		wantErr        bool
	}{
		{"curated", "USD", 2900, false},
		{"preferred", "USD", 5900, false},
		{"curated", "NGN", 2500000, false},
		{"preferred", "ngn", 5000000, false},
		{"essential", "USD", 0, true},
		{"curated", "EUR", 0, true},
		{"gold", "USD", 0, true},
	}
	for _, c := range cases {
		got, err := s.PriceFor(c.tier, c.currency)
		if c.wantErr {
			if err == nil {
				t.Fatalf("%s/%s: expected error", c.tier, c.currency)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Fatalf("%s/%s: want %d, got %d err=%v", c.tier, c.currency, c.want, got, err)
		}
	}
}

func TestWebhookSignature(t *testing.T) {
	body := []byte(`{"event":"charge.success","data":{"reference":"ref_1"}}`)
	sig := SignWebhook("secret", body)
	if sig == "" || len(sig) != 128 {
		t.Fatalf("expected 128 hex chars, got %d", len(sig))
	}
	if sig == SignWebhook("other-secret", body) {
		t.Fatal("signature must depend on the secret")
	}
	s := NewService(nil, &config.Config{PaystackWebhookSecret: "secret"}, &MockProvider{})
	if s.WebhookSecret() != "secret" {
		t.Fatal("expected configured secret")
	}
}

func TestMockProviderDeterministic(t *testing.T) {
	p := &MockProvider{BaseURL: "http://localhost:8080"}
	res, err := p.Initialize(nil, InitRequest{Reference: "elira_abc"})
	if err != nil {
		t.Fatal(err)
	}
	if res.ProviderTxID != "elira_abc" || res.AuthorizationURL == "" {
		t.Fatalf("unexpected init result %+v", res)
	}
	rc, err := p.VerifyReceipt(nil, "receipt-12345678")
	if err != nil {
		t.Fatal(err)
	}
	if rc.CustomerRef == "" || !rc.ExpiresAt.After(time.Now()) {
		t.Fatalf("unexpected receipt %+v", rc)
	}
}

func TestRawID(t *testing.T) {
	if got := rawID([]byte(`"evt_1"`)); got != "evt_1" {
		t.Fatalf("quoted id: %q", got)
	}
	if got := rawID([]byte(`12345`)); got != "12345" {
		t.Fatalf("numeric id: %q", got)
	}
	if got := rawID(nil); got != "" {
		t.Fatalf("empty id: %q", got)
	}
}
