package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"elira/internal/discovery"
	"elira/internal/matching"
	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
)

func (s *Server) discoveryFeed(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	q := r.URL.Query()

	opts := discovery.Options{
		Intent:       q.Get("intent"),
		VerifiedOnly: q.Get("verified") == "true",
		OnlineOnly:   q.Get("online") == "true",
		Language:     q.Get("language"),
		Cursor:       q.Get("cursor"),
	}
	if v := q.Get("radius_km"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return apperr.Validation("invalid_radius", "radius_km must be a number")
		}
		opts.RadiusKm = &f
	}
	if v := q.Get("min_age"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return apperr.Validation("invalid_age_range", "min_age must be an integer")
		}
		opts.MinAge = &n
	}
	if v := q.Get("max_age"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return apperr.Validation("invalid_age_range", "max_age must be an integer")
		}
		opts.MaxAge = &n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return apperr.Validation("invalid_limit", "limit must be an integer")
		}
		opts.Limit = n
	}
	if v := q.Get("interests"); v != "" {
		for _, part := range strings.Split(v, ",") {
			if p := strings.TrimSpace(part); p != "" {
				opts.Interests = append(opts.Interests, p)
			}
		}
	}

	cards, next, err := s.Discovery.Feed(r.Context(), id.UserID, opts)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": cards, "next_cursor": next})
	return nil
}

type interactRequest struct {
	TargetID       string `json:"target_id"`
	Action         string `json:"action"`
	Note           string `json:"note,omitempty"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (s *Server) interact(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req interactRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	target, err := uuid.Parse(req.TargetID)
	if err != nil {
		return apperr.Validation("invalid_target", "target_id must be a UUID")
	}
	key := req.IdempotencyKey
	if key == "" {
		key = r.Header.Get("Idempotency-Key")
	}
	res, err := s.Matching.Interact(r.Context(), id.UserID, matching.InteractInput{
		TargetID: target, Action: req.Action, Note: req.Note, IdempotencyKey: key,
	})
	if err != nil {
		return err
	}
	status := http.StatusOK
	if res.Matched {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, res)
	return nil
}

func (s *Server) listMatches(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	matches, err := s.Matching.ListMatches(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": matches})
	return nil
}

func (s *Server) beeline(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	admirers, total, err := s.Matching.Beeline(r.Context(), id.UserID, limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": admirers, "count": total})
	return nil
}