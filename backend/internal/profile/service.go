package profile

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/platform/apperr"
)

type Profile struct {
	UserID            uuid.UUID `json:"user_id"`
	DisplayName       string    `json:"display_name"`
	Gender            string    `json:"gender"`
	Intent            string    `json:"intent"`
	Bio               string    `json:"bio"`
	City              string    `json:"city"`
	Language          string    `json:"language"`
	Lat               *float64  `json:"lat,omitempty"`
	Lng               *float64  `json:"lng,omitempty"`
	LocationPrecision string    `json:"location_precision"`
	GhostMode         bool      `json:"ghost_mode"`
	Interests         []string  `json:"interests"`
	PhotoURLs         []string  `json:"photo_urls"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type UpsertInput struct {
	DisplayName       string
	Gender            string
	Intent            string
	Bio               string
	City              string
	Language          string
	Lat               *float64
	Lng               *float64
	LocationPrecision string
	Interests         []string
	PhotoURLs         []string
}

type SettingsInput struct {
	GhostMode         *bool
	LocationPrecision *string
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func (s *Service) Upsert(ctx context.Context, userID uuid.UUID, in UpsertInput) (Profile, error) {
	name := strings.TrimSpace(in.DisplayName)
	if len([]rune(name)) < 2 || len([]rune(name)) > 64 {
		return Profile{}, apperr.Validation("invalid_display_name", "display name must be 2-64 characters")
	}
	if strings.TrimSpace(in.Gender) == "" {
		return Profile{}, apperr.Validation("invalid_gender", "gender is required")
	}
	if strings.TrimSpace(in.Intent) == "" {
		return Profile{}, apperr.Validation("invalid_intent", "relationship intent is required")
	}
	if len([]rune(in.Bio)) > 1000 {
		return Profile{}, apperr.Validation("invalid_bio", "bio must be at most 1000 characters")
	}
	if len(in.Interests) > 20 {
		return Profile{}, apperr.Validation("too_many_interests", "at most 20 interests are allowed")
	}
	if len(in.PhotoURLs) > 12 {
		return Profile{}, apperr.Validation("too_many_photos", "at most 12 photos are allowed")
	}
	if (in.Lat == nil) != (in.Lng == nil) {
		return Profile{}, apperr.Validation("invalid_location", "lat and lng must be provided together")
	}
	if in.Lat != nil && (*in.Lat < -90 || *in.Lat > 90 || *in.Lng < -180 || *in.Lng > 180) {
		return Profile{}, apperr.Validation("invalid_location", "coordinates are out of range")
	}
	precision := in.LocationPrecision
	if precision == "" {
		precision = "city"
	}
	if precision != "city" && precision != "exact" {
		return Profile{}, apperr.Validation("invalid_location_precision", "location precision must be 'city' or 'exact'")
	}
	lang := in.Language
	if lang == "" {
		lang = "en"
	}

	interests := in.Interests
	if interests == nil {
		interests = []string{}
	}
	photos := in.PhotoURLs
	if photos == nil {
		photos = []string{}
	}

	var p Profile
	err := s.pool.QueryRow(ctx, `
		INSERT INTO profiles (user_id, display_name, gender, intent, bio, city, language,
		                      location, location_precision, interests, photo_urls)
		VALUES ($1,$2,$3,$4,$5,$6,$7,
		        CASE WHEN $8::float8 IS NULL THEN NULL
		             ELSE ST_SetSRID(ST_MakePoint($9::float8, $8::float8), 4326)::geography END,
		        $10,$11,$12)
		ON CONFLICT (user_id) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			gender = EXCLUDED.gender,
			intent = EXCLUDED.intent,
			bio = EXCLUDED.bio,
			city = EXCLUDED.city,
			language = EXCLUDED.language,
			location = EXCLUDED.location,
			location_precision = EXCLUDED.location_precision,
			interests = EXCLUDED.interests,
			photo_urls = EXCLUDED.photo_urls,
			updated_at = NOW()
		RETURNING user_id, display_name, gender, intent, COALESCE(bio,''), COALESCE(city,''), language,
		          ST_Y(location::geometry), ST_X(location::geometry),
		          location_precision, ghost_mode, interests, photo_urls, updated_at`,
		userID, name, in.Gender, in.Intent, in.Bio, in.City, lang,
		in.Lat, in.Lng, precision, interests, photos,
	).Scan(&p.UserID, &p.DisplayName, &p.Gender, &p.Intent, &p.Bio, &p.City, &p.Language,
		&p.Lat, &p.Lng, &p.LocationPrecision, &p.GhostMode, &p.Interests, &p.PhotoURLs, &p.UpdatedAt)
	if err != nil {
		return Profile{}, apperr.Internal(err)
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO audit_logs (actor_id, action) VALUES ($1, 'profile.updated')`, userID)
	return p, nil
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (Profile, error) {
	var p Profile
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, display_name, gender, intent, COALESCE(bio,''), COALESCE(city,''), language,
		       ST_Y(location::geometry), ST_X(location::geometry),
		       location_precision, ghost_mode, interests, photo_urls, updated_at
		FROM profiles WHERE user_id = $1`, userID,
	).Scan(&p.UserID, &p.DisplayName, &p.Gender, &p.Intent, &p.Bio, &p.City, &p.Language,
		&p.Lat, &p.Lng, &p.LocationPrecision, &p.GhostMode, &p.Interests, &p.PhotoURLs, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, apperr.NotFound("profile not set up yet")
	}
	if err != nil {
		return Profile{}, apperr.Internal(err)
	}
	return p, nil
}

func (s *Service) UpdateSettings(ctx context.Context, userID uuid.UUID, in SettingsInput) (Profile, error) {
	if in.GhostMode != nil {
		if _, err := s.pool.Exec(ctx,
			`UPDATE profiles SET ghost_mode = $2, updated_at = NOW() WHERE user_id = $1`, userID, *in.GhostMode); err != nil {
			return Profile{}, apperr.Internal(err)
		}
	}
	if in.LocationPrecision != nil {
		if *in.LocationPrecision != "city" && *in.LocationPrecision != "exact" {
			return Profile{}, apperr.Validation("invalid_location_precision", "location precision must be 'city' or 'exact'")
		}
		if _, err := s.pool.Exec(ctx,
			`UPDATE profiles SET location_precision = $2, updated_at = NOW() WHERE user_id = $1`, userID, *in.LocationPrecision); err != nil {
			return Profile{}, apperr.Internal(err)
		}
	}
	return s.Get(ctx, userID)
}
