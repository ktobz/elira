package httpapi

import (
	"fmt"
	"net/http"

	"elira/internal/platform/httpx"
)

func (s *Server) requestExport(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	e, err := s.Account.RequestExport(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{"export": e})
	return nil
}

func (s *Server) listExports(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	exports, err := s.Account.ListExports(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": exports})
	return nil
}

func (s *Server) pauseAccount(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	if err := s.Account.Pause(r.Context(), id.UserID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) resumeAccount(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	if err := s.Account.Resume(r.Context(), id.UserID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type deleteAccountRequest struct {
	Password string `json:"password"`
}

func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req deleteAccountRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	if err := s.Account.Delete(r.Context(), id.UserID, req.Password); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"status":  "deletion_scheduled",
		"message": "Your account is hidden now and will be permanently deleted after a 30-day cooling-off period.",
	})
	return nil
}

func (s *Server) downloadExport(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	exportID, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	path, err := s.Account.ExportPath(r.Context(), id.UserID, exportID)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="elira-export-%s.zip"`, exportID))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
	return nil
}