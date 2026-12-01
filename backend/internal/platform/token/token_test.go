package token

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestIssueAndParse(t *testing.T) {
	m, err := NewManager([][]byte{[]byte("first-signing-key-0123456789"), []byte("second-signing-key-0123456789")}, 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	uid := uuid.New()
	raw, exp, err := m.IssueAccess(uid, "device-1")
	if err != nil {
		t.Fatal(err)
	}
	if !exp.After(time.Now()) {
		t.Fatal("expiry must be in the future")
	}
	id, err := m.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if id.UserID != uid || id.DeviceID != "device-1" || id.TokenID == "" {
		t.Fatalf("unexpected identity %+v", id)
	}

	if _, err := m.Parse(raw + "x"); err == nil {
		t.Fatal("tampered token must fail")
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	m, err := NewManager([][]byte{[]byte("signing-key-0123456789abcdef")}, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := m.IssueAccess(uuid.New(), "d")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := m.Parse(raw); err == nil {
		t.Fatal("expired token must be rejected")
	}
}

func TestManagerValidation(t *testing.T) {
	if _, err := NewManager(nil, time.Minute); err == nil {
		t.Fatal("expected error for no keys")
	}
	if _, err := NewManager([][]byte{[]byte("k")}, 0); err == nil {
		t.Fatal("expected error for zero ttl")
	}
}
