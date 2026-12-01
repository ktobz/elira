package httpapi

import (
	"net/http"

	"elira/internal/platform/httpx"
	"elira/internal/profile"
)

type profileBody struct {
	DisplayName       string   `json:"display_name"`
	Gender            string   `json:"gender"`
	Intent            string   `json:"intent"`
	Bio               string   `json:"bio,omitempty"`
	City              string   `json:"city,omitempty"`
	Language          string   `json:"language,omitempty"`
	Lat               *float64 `json:"lat,omitempty"`
	Lng               *float64 `json:"lng,omitempty"`
	LocationPrecision string   `json:"location_precision,omitempty"`
	Interests         []string `json:"interests,omitempty"`
	PhotoURLs         []string `json:"photo_urls,omitempty"`
}

func (s *Server) getProfile(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	p, err := s.Profiles.Get(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": p})
	return nil
}

func (s *Server) putProfile(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var body profileBody
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	p, err := s.Profiles.Upsert(r.Context(), id.UserID, profile.UpsertInput{
		DisplayName: body.DisplayName, Gender: body.Gender, Intent: body.Intent,
		Bio: body.Bio, City: body.City, Language: body.Language,
		Lat: body.Lat, Lng: body.Lng, LocationPrecision: body.LocationPrecision,
		Interests: body.Interests, PhotoURLs: body.PhotoURLs,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": p})
	return nil
}

type settingsBody struct {
	GhostMode         *bool   `json:"ghost_mode,omitempty"`
	LocationPrecision *string `json:"location_precision,omitempty"`
}

func (s *Server) patchProfileSettings(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var body settingsBody
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	p, err := s.Profiles.UpdateSettings(r.Context(), id.UserID, profile.SettingsInput{
		GhostMode: body.GhostMode, LocationPrecision: body.LocationPrecision,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": p})
	return nil
}
