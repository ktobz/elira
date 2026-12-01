// Package seed creates believable demo members for local development. It is not
// wired into production; the HTTP surface is guarded by environment and admin
// token, and the CLI is for developers only.
package seed

import (
	"context"
	"golang.org/x/crypto/bcrypt"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Demo struct {
	Email     string
	Name      string
	Gender    string
	Intent    string
	Birthdate string
	Password  string
	City      string
	Lat       float64
	Lng       float64
	Bio       string
	Interests []string
	Photos    []string
}

var Demos = []Demo{
	{
		Email: "demo.amara@elira.dev", Name: "Amara", Gender: "woman", Intent: "long_term",
		Birthdate: "1998-04-12", City: "Lagos", Lat: 6.5244, Lng: 3.3792,
		Bio: "Architect. I keep Sundays for the Lekki market and long walks by the water. I care about how a room feels, and how a conversation lands.",
		Interests: []string{"Architecture", "Natural wine", "Philosophy"},
		Photos:    []string{"https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=1000&q=80"},
	},
	{
		Email: "demo.marceau@elira.dev", Name: "Marceau", Gender: "man", Intent: "long_term",
		Birthdate: "1992-07-22", City: "Lagos", Lat: 6.5310, Lng: 3.3800,
		Bio: "Designer and occasional cook. I believe in slow dinners, honest questions, and the kind of silence that isn't awkward.",
		Interests: []string{"Design", "Cooking", "Jazz"},
		Photos:    []string{"https://images.unsplash.com/photo-1506794778202-cad84cf45f1d?w=1000&q=80"},
	},
	{
		Email: "demo.ife@elira.dev", Name: "Ife", Gender: "woman", Intent: "friendship",
		Birthdate: "1997-01-15", City: "Lagos", Lat: 6.5160, Lng: 3.3710,
		Bio: "Documentary photographer. Most weekends I am chasing light somewhere in the city. Looking for people who are curious about the world.",
		Interests: []string{"Photography", "Travel", "Art"},
		Photos:    []string{"https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=1000&q=80"},
	},
	{
		Email: "demo.zainab@elira.dev", Name: "Zainab", Gender: "woman", Intent: "long_term",
		Birthdate: "1995-09-30", City: "Lagos", Lat: 6.5400, Lng: 3.3950,
		Bio: "Product manager by day, baker by night. Ask me about sourdough, books I have re-read, or why I think kindness is a skill.",
		Interests: []string{"Baking", "Literature", "Cycling"},
		Photos:    []string{"https://images.unsplash.com/photo-1524504388940-b1c1722653e1?w=1000&q=80"},
	},
	{
		Email: "demo.tobi@elira.dev", Name: "Tobi", Gender: "man", Intent: "short_term",
		Birthdate: "1990-12-05", City: "Lagos", Lat: 6.5200, Lng: 3.3600,
		Bio: "Founder, runner, terrible dancer. I value directness and a good playlist. Currently training for a half marathon.",
		Interests: []string{"Running", "Music", "Startups"},
		Photos:    []string{"https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=1000&q=80"},
	},
	{
		Email: "demo.ada@elira.dev", Name: "Ada", Gender: "woman", Intent: "long_term",
		Birthdate: "1994-03-11", City: "Lagos", Lat: 6.5350, Lng: 3.3900,
		Bio: "Physician. I will always choose the sea over the city, and a real conversation over small talk. Tell me what you are building.",
		Interests: []string{"Medicine", "Sailing", "Podcasts"},
		Photos:    []string{"https://images.unsplash.com/photo-1517841905240-472988babdf9?w=1000&q=80"},
	},
	{
		Email: "demo.viewer@elira.dev", Name: "Noah", Gender: "man", Intent: "long_term",
		Birthdate: "1994-11-02", City: "Lagos", Lat: 6.5270, Lng: 3.3745,
		Password: "demo-password-123",
		Bio: "Filmmaker. Sundays are for the market and a long lunch. I am looking for someone who asks better questions than I do.",
		Interests: []string{"Film", "Design", "Food"},
		Photos:    []string{"https://images.unsplash.com/photo-1500648767791-00dcc994a43e?w=1000&q=80"},
	},
}

func Run(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	seeded := 0
	for _, d := range Demos {
		passwordHash := "!"
		if d.Password != "" {
			hash, err := bcrypt.GenerateFromPassword([]byte(d.Password), 10)
			if err != nil {
				return seeded, fmt.Errorf("hash demo password: %w", err)
			}
			passwordHash = string(hash)
		}
		var id uuid.UUID
		err := pool.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, birthdate, is_verified, verification_tier)
			VALUES ($1, $2, $3, TRUE, 'id')
			ON CONFLICT (lower(email)) DO UPDATE
			SET is_verified = TRUE, verification_tier = 'id', updated_at = NOW()
			RETURNING id`, d.Email, passwordHash, d.Birthdate).Scan(&id)
		if err != nil {
			return seeded, fmt.Errorf("seed user %s: %w", d.Email, err)
		}

		if _, err := pool.Exec(ctx, `
			INSERT INTO profiles (user_id, display_name, gender, intent, bio, city, language,
			                      location, location_precision, interests, photo_urls)
			VALUES ($1, $2, $3, $4, $5, $6, 'en',
			        ST_SetSRID(ST_MakePoint($8, $7), 4326)::geography, 'exact', $9, $10)
			ON CONFLICT (user_id) DO UPDATE SET
				display_name = EXCLUDED.display_name,
				gender = EXCLUDED.gender,
				intent = EXCLUDED.intent,
				bio = EXCLUDED.bio,
				city = EXCLUDED.city,
				location = EXCLUDED.location,
				location_precision = EXCLUDED.location_precision,
				interests = EXCLUDED.interests,
				photo_urls = EXCLUDED.photo_urls,
				updated_at = NOW()`,
			id, d.Name, d.Gender, d.Intent, d.Bio, d.City, d.Lat, d.Lng, d.Interests, d.Photos,
		); err != nil {
			return seeded, fmt.Errorf("seed profile %s: %w", d.Email, err)
		}
		seeded++
	}
	return seeded, nil
}
