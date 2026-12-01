package notify

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/platform/apperr"
)

type QuietHours struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

type Channels struct {
	Push  bool `json:"push"`
	Email bool `json:"email"`
	SMS   bool `json:"sms"`
}

type Prefs struct {
	QuietHours QuietHours `json:"quiet_hours"`
	Channels   Channels   `json:"channels"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

var clockPattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func defaults() Prefs {
	return Prefs{
		QuietHours: QuietHours{Enabled: false, Start: "23:00", End: "08:00"},
		Channels:   Channels{Push: true, Email: true, SMS: false},
	}
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (Prefs, error) {
	var rawQuiet, rawChannels []byte
	var updated time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT quiet_hours, channels, updated_at FROM notification_prefs WHERE user_id = $1`,
		userID).Scan(&rawQuiet, &rawChannels, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		d := defaults()
		q, _ := json.Marshal(d.QuietHours)
		c, _ := json.Marshal(d.Channels)
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO notification_prefs (user_id, quiet_hours, channels)
			VALUES ($1, $2, $3)
			ON CONFLICT (user_id) DO NOTHING`, userID, q, c); err != nil {
			return Prefs{}, apperr.Internal(err)
		}
		return s.Get(ctx, userID)
	}
	if err != nil {
		return Prefs{}, apperr.Internal(err)
	}

	out := defaults()
	if err := json.Unmarshal(rawQuiet, &out.QuietHours); err != nil {
		return Prefs{}, apperr.Internal(err)
	}
	if err := json.Unmarshal(rawChannels, &out.Channels); err != nil {
		return Prefs{}, apperr.Internal(err)
	}
	out.UpdatedAt = updated
	return out, nil
}

func (s *Service) Update(ctx context.Context, userID uuid.UUID, in Prefs) (Prefs, error) {
	if in.QuietHours.Enabled {
		if !clockPattern.MatchString(in.QuietHours.Start) || !clockPattern.MatchString(in.QuietHours.End) {
			return Prefs{}, apperr.Validation("invalid_quiet_hours", "quiet hours must use HH:MM in 24-hour time")
		}
		if in.QuietHours.Start == in.QuietHours.End {
			return Prefs{}, apperr.Validation("invalid_quiet_hours", "quiet hours start and end must differ")
		}
	}
	if !in.Channels.Push && !in.Channels.Email && !in.Channels.SMS {
		return Prefs{}, apperr.Validation("no_channels", "enable at least one notification channel")
	}

	q, err := json.Marshal(in.QuietHours)
	if err != nil {
		return Prefs{}, apperr.Internal(err)
	}
	c, err := json.Marshal(in.Channels)
	if err != nil {
		return Prefs{}, apperr.Internal(err)
	}
	var updated time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO notification_prefs (user_id, quiet_hours, channels, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET quiet_hours = EXCLUDED.quiet_hours,
		    channels = EXCLUDED.channels,
		    updated_at = NOW()
		RETURNING updated_at`, userID, q, c).Scan(&updated)
	if err != nil {
		return Prefs{}, apperr.Internal(err)
	}
	in.UpdatedAt = updated
	return in, nil
}
