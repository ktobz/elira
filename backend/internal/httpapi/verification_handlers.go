package httpapi

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
)

type verificationSubmitRequest struct {
	SelfieKey string `json:"selfie_key"`
	IDDocKey  string `json:"id_doc_key"`
}

func (s *Server) submitVerification(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req verificationSubmitRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	sub, err := s.Verification.Submit(r.Context(), id.UserID, req.SelfieKey, req.IDDocKey)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{"submission": sub})
	return nil
}

func (s *Server) verificationStatus(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	sub, err := s.Verification.Status(r.Context(), id.UserID)
	if err != nil {
		if e, ok := apperr.As(err); ok && e.Kind == apperr.KindNotFound {
			httpx.WriteJSON(w, http.StatusOK, map[string]any{"submission": nil})
			return nil
		}
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"submission": sub})
	return nil
}

func (s *Server) adminVerificationQueue(w http.ResponseWriter, r *http.Request) error {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	queue, err := s.Verification.Queue(r.Context(), limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": queue})
	return nil
}

type verificationDecisionRequest struct {
	Approve bool   `json:"approve"`
	Reason  string `json:"reason,omitempty"`
}

func (s *Server) adminVerificationDecision(w http.ResponseWriter, r *http.Request) error {
	subID, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	var req verificationDecisionRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	sub, err := s.Verification.Decide(r.Context(), uuid.Nil, subID, req.Approve, req.Reason)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"submission": sub})
	return nil
}
