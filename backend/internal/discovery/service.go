package discovery

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/platform/apperr"
	"elira/internal/platform/presence"
)

type Card struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Age         int       `json:"age"`
	City        string    `json:"city"`
	Intent      string    `json:"intent"`
	Bio         string    `json:"bio"`
	DistanceKm  float64   `json:"distance_km"`
	Verified    bool      `json:"verified"`
	Online      bool      `json:"online"`
	Interests   []string  `json:"interests"`
	PhotoURLs   []string  `json:"photo_urls"`
}

type Options struct {
	RadiusKm     *float64
	MinAge       *int
	MaxAge       *int
	Intent       string
	Interests    []string
	VerifiedOnly bool
	OnlineOnly   bool
	Language     string
	Cursor       string
	Limit        int
}

type Service struct {
	pool     *pgxpool.Pool
	presence presence.Store
	now      func() time.Time
}

func NewService(pool *pgxpool.Pool, pres presence.Store) *Service {
	return &Service{pool: pool, presence: pres, now: time.Now}
}

type page struct {
	rows []struct {
		id        uuid.UUID
		name      string
		birthdate time.Time
		city      string
		intent    string
		bio       string
		interests []string
		photos    []string
		verified  bool
		ghost     bool
		distance  float64
	}
	lastDistance float64
	lastID       uuid.UUID
}

// Feed returns a deterministic, cursor-paginated discovery page. The ordering
// key is (distance_km, user_id) so refreshes never reshuffle results.
func (s *Service) Feed(ctx context.Context, viewer uuid.UUID, opts Options) ([]Card, string, error) {
	limit := opts.Limit
	if limit <= 0 || limit > 7 {
		limit = 7
	}
	if (opts.MinAge != nil && *opts.MinAge < 18) || (opts.MaxAge != nil && *opts.MaxAge > 120) {
		return nil, "", apperr.Validation("invalid_age_range", "age range must be between 18 and 120")
	}
	if opts.MinAge != nil && opts.MaxAge != nil && *opts.MinAge > *opts.MaxAge {
		return nil, "", apperr.Validation("invalid_age_range", "minimum age cannot exceed maximum age")
	}

	cursorDist, cursorID, err := decodeCursor(opts.Cursor)
	if err != nil {
		return nil, "", err
	}

	var radius *float64
	if opts.RadiusKm != nil {
		if *opts.RadiusKm <= 0 || *opts.RadiusKm > 500 {
			return nil, "", apperr.Validation("invalid_radius", "radius must be between 0 and 500 km")
		}
		radius = opts.RadiusKm
	}
	intent := strings.TrimSpace(opts.Intent)
	lang := strings.TrimSpace(opts.Language)

	var interests []string
	if len(opts.Interests) > 0 {
		interests = opts.Interests
	}

	fetch := limit * 4
	if opts.OnlineOnly {
		fetch = limit * 8
	}

	rows, err := s.pool.Query(ctx, `
		WITH viewer AS (
			SELECT location FROM profiles WHERE user_id = $1
		)
		SELECT q.user_id, q.display_name, q.birthdate, q.city, q.intent, q.bio,
		       q.interests, q.photo_urls, q.verified, q.ghost_mode, q.distance_km
		FROM (
			SELECT p.user_id AS user_id,
			       p.display_name AS display_name,
			       u.birthdate AS birthdate,
			       COALESCE(p.city,'') AS city,
			       p.intent AS intent,
			       COALESCE(p.bio,'') AS bio,
			       p.interests AS interests,
			       p.photo_urls AS photo_urls,
			       u.is_verified AS verified,
			       p.ghost_mode AS ghost_mode,
			       CASE WHEN v.location IS NOT NULL AND p.location IS NOT NULL
			            THEN ST_Distance(p.location, v.location) / 1000.0
			            ELSE 0 END AS distance_km
			FROM profiles p
			JOIN users u ON u.id = p.user_id
			LEFT JOIN viewer v ON TRUE
			WHERE u.id <> $1
			  AND u.status = 'active'
			  AND (v.location IS NULL OR p.location IS NOT NULL)
			  AND NOT EXISTS (
			      SELECT 1 FROM interactions i WHERE i.actor_id = $1 AND i.target_id = p.user_id)
			  AND NOT EXISTS (
			      SELECT 1 FROM blocks b
			      WHERE (b.blocker_id = $1 AND b.blocked_id = p.user_id)
			         OR (b.blocker_id = p.user_id AND b.blocked_id = $1))
			  AND ($2::int IS NULL OR date_part('year', age(u.birthdate)) >= $2)
			  AND ($3::int IS NULL OR date_part('year', age(u.birthdate)) <= $3)
			  AND ($4::text = '' OR p.intent = $4)
			  AND ($5::text[] IS NULL OR p.interests && $5::text[])
			  AND ($6::boolean IS NOT TRUE OR u.is_verified = TRUE)
			  AND ($7::text = '' OR p.language = $7)
			  AND ($8::float8 IS NULL OR v.location IS NULL OR p.location IS NULL
			       OR ST_DWithin(p.location, v.location, $8 * 1000.0))
		) q
		WHERE ($9::float8 IS NULL OR (q.distance_km, q.user_id) > ($9::float8, $10::uuid))
		ORDER BY q.distance_km ASC, q.user_id ASC
		LIMIT $11`,
		viewer, opts.MinAge, opts.MaxAge, intent, interests, opts.VerifiedOnly, lang, radius,
		cursorDist, cursorID, fetch,
	)
	if err != nil {
		return nil, "", apperr.Internal(err)
	}
	defer rows.Close()

	cards := make([]Card, 0, limit)
	var lastDist float64
	var lastID uuid.UUID
	ids := make([]uuid.UUID, 0, fetch)
	type raw struct {
		card  Card
		ghost bool
	}
	raws := make([]raw, 0, fetch)
	for rows.Next() {
		var c Card
		var birthdate time.Time
		var ghost bool
		if err := rows.Scan(&c.UserID, &c.DisplayName, &birthdate, &c.City, &c.Intent, &c.Bio,
			&c.Interests, &c.PhotoURLs, &c.Verified, &ghost, &c.DistanceKm); err != nil {
			return nil, "", apperr.Internal(err)
		}
		c.Age = ageFromBirthdate(birthdate, s.now())
		raws = append(raws, raw{card: c, ghost: ghost})
		ids = append(ids, c.UserID)
	}

	onlineMap := s.presence.Online(ctx, ids)
	for _, r := range raws {
		online := onlineMap[r.card.UserID]
		if r.ghost {
			online = false
		}
		r.card.Online = online
		if opts.OnlineOnly && !online {
			continue
		}
		cards = append(cards, r.card)
		lastDist = r.card.DistanceKm
		lastID = r.card.UserID
		if len(cards) == limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", apperr.Internal(err)
	}

	next := ""
	if len(cards) == limit {
		next = encodeCursor(lastDist, lastID)
	}
	return cards, next, nil
}

func ageFromBirthdate(b time.Time, now time.Time) int {
	years := now.Year() - b.Year()
	if now.Month() < b.Month() || (now.Month() == b.Month() && now.Day() < b.Day()) {
		years--
	}
	return years
}

func encodeCursor(dist float64, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%.6f|%s", dist, id)))
}

func decodeCursor(raw string) (*float64, *uuid.UUID, error) {
	if raw == "" {
		return nil, nil, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, nil, apperr.Validation("invalid_cursor", "cursor is not valid")
	}
	parts := strings.SplitN(string(decoded), "|", 2)
	if len(parts) != 2 {
		return nil, nil, apperr.Validation("invalid_cursor", "cursor is not valid")
	}
	var dist float64
	if _, err := fmt.Sscanf(parts[0], "%f", &dist); err != nil {
		return nil, nil, apperr.Validation("invalid_cursor", "cursor is not valid")
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return nil, nil, apperr.Validation("invalid_cursor", "cursor is not valid")
	}
	return &dist, &id, nil
}
