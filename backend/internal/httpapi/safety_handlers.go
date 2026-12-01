package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
	"elira/internal/safety"
)

type reportRequest struct {
	ReportedID      string  `json:"reported_id"`
	Reason          string  `json:"reason"`
	Notes           string  `json:"notes,omitempty"`
	IncludeEvidence bool    `json:"include_evidence,omitempty"`
	ConversationID  *string `json:"conversation_id,omitempty"`
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req reportRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	reported, err := parseUUIDParam(req.ReportedID, "reported_id")
	if err != nil {
		return err
	}
	var convID *uuid.UUID
	if req.ConversationID != nil && *req.ConversationID != "" {
		parsed, perr := parseUUIDParam(*req.ConversationID, "conversation_id")
		if perr != nil {
			return perr
		}
		convID = &parsed
	}
	rep, err := s.Safety.Report(r.Context(), id.UserID, safety.ReportInput{
		ReportedID: reported, Reason: req.Reason, Notes: req.Notes,
		IncludeEvidence: req.IncludeEvidence, ConversationID: convID,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"report": rep})
	return nil
}

type blockRequest struct {
	UserID string `json:"user_id"`
}

func (s *Server) block(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req blockRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	blocked, err := parseUUIDParam(req.UserID, "user_id")
	if err != nil {
		return err
	}
	if err := s.Safety.Block(r.Context(), id.UserID, blocked); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) unblock(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	blocked, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Safety.Unblock(r.Context(), id.UserID, blocked); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) listBlocked(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	blocked, err := s.Safety.ListBlocked(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": blocked})
	return nil
}

func parseUUIDParam(raw, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperr.Validation("invalid_"+field, field+" must be a UUID")
	}
	return id, nil
}
