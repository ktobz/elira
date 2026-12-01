package safety

import (
	"bytes"
	"testing"
	"time"
)

func TestSeverityClassification(t *testing.T) {
	cases := map[string]string{
		"threat":       "critical",
		"csam":         "critical",
		"exploitation": "critical",
		"harassment":   "high",
		"impersonation": "high",
		"scam":         "high",
		"inappropriate": "normal",
		"other":        "normal",
	}
	for reason, want := range cases {
		if got := severityFor(reason); got != want {
			t.Fatalf("%s: want %s got %s", reason, want, got)
		}
	}
}

func TestEvidenceSealRoundTrip(t *testing.T) {
	s := NewService(nil, []byte("evidence-key-for-tests-0123456789"), map[string]time.Duration{"high": 4 * time.Hour})
	plain := []byte(`[{"sender_id":"a","seq":1,"body":"evidence"}]`)
	sealed, err := s.seal(plain)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(sealed, plain) {
		t.Fatal("evidence must not be stored in plaintext")
	}
	opened, err := s.Open(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, plain) {
		t.Fatalf("round trip mismatch: %s", opened)
	}
	sealed[len(sealed)-1] ^= 0xff
	if _, err := s.Open(sealed); err == nil {
		t.Fatal("tampered evidence must fail authentication")
	}
	if _, err := s.Open(nil); err == nil {
		t.Fatal("empty evidence must fail")
	}
}
