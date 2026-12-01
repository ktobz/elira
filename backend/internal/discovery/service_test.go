package discovery

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCursorRoundTrip(t *testing.T) {
	id := uuid.New()
	raw := encodeCursor(12.345678, id)
	dist, gotID, err := decodeCursor(raw)
	if err != nil {
		t.Fatal(err)
	}
	if dist == nil || gotID == nil || *gotID != id {
		t.Fatalf("bad cursor round trip: %v %v", dist, gotID)
	}
	if diff := *dist - 12.345678; diff > 0.000001 || diff < -0.000001 {
		t.Fatalf("distance drifted: %f", *dist)
	}

	if d, i, err := decodeCursor(""); err != nil || d != nil || i != nil {
		t.Fatal("empty cursor must be a no-op")
	}
	if _, _, err := decodeCursor("!!!not-base64!!!"); err == nil {
		t.Fatal("expected invalid cursor error")
	}
}

func TestAgeFromBirthdate(t *testing.T) {
	now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		birth time.Time
		want  int
	}{
		{time.Date(1996, 11, 27, 0, 0, 0, 0, time.UTC), 30},
		{time.Date(1996, 11, 28, 0, 0, 0, 0, time.UTC), 29},
		{time.Date(1996, 10, 1, 0, 0, 0, 0, time.UTC), 30},
	}
	for _, c := range cases {
		if got := ageFromBirthdate(c.birth, now); got != c.want {
			t.Fatalf("birth %s: want %d got %d", c.birth, c.want, got)
		}
	}
}
