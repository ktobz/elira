package httpapi

import (
	"net/http"

	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
	"elira/internal/seed"
)

// devSeed populates believable demo members for local exploration. It is
// unreachable in production and still requires the admin token in development.
func (s *Server) devSeed(w http.ResponseWriter, r *http.Request) error {
	if s.Cfg.IsProd() {
		return apperr.NotFound("not found")
	}
	n, err := seed.Run(r.Context(), s.Pool)
	if err != nil {
		return apperr.Internal(err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"seeded": n})
	return nil
}
