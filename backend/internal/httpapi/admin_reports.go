package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"elira/internal/platform/httpx"
)

func (s *Server) adminReportQueue(w http.ResponseWriter, r *http.Request) error {
	status := r.URL.Query().Get("status")
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	reports, err := s.Safety.ListReports(r.Context(), status, limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": reports})
	return nil
}

type reportDecisionRequest struct {
	Action string `json:"action"`
	Reason string `json:"reason,omitempty"`
}

func (s *Server) adminReportDecision(w http.ResponseWriter, r *http.Request) error {
	id, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	var req reportDecisionRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	rep, err := s.Safety.DecideReport(r.Context(), reviewerID(r), id, req.Action, req.Reason)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"report": rep})
	return nil
}

func reviewerID(_ *http.Request) uuid.UUID { return uuid.Nil }