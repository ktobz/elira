package httpapi

import (
	"net/http"
	"time"

	"elira/internal/auth"
	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
)

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	Birthdate   string `json:"birthdate"`
	PhoneNumber string `json:"phone_number,omitempty"`
}

type authResponse struct {
	User   auth.User   `json:"user"`
	Tokens auth.Tokens `json:"tokens"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var req registerRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	bd, err := time.Parse("2006-01-02", req.Birthdate)
	if err != nil {
		return apperr.Validation("invalid_birthdate", "birthdate must use YYYY-MM-DD")
	}
	user, tokens, err := s.Auth.Register(r.Context(), auth.RegisterInput{
		Email: req.Email, Password: req.Password, Birthdate: bd,
		Phone: req.PhoneNumber, DeviceID: r.Header.Get("X-Device-ID"),
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, authResponse{User: user, Tokens: tokens})
	return nil
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var req loginRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	user, tokens, err := s.Auth.Login(r.Context(), req.Email, req.Password, r.Header.Get("X-Device-ID"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, authResponse{User: user, Tokens: tokens})
	return nil
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) error {
	var req refreshRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	tokens, err := s.Auth.Refresh(r.Context(), req.RefreshToken, r.Header.Get("X-Device-ID"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"tokens": tokens})
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	var req refreshRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	if err := s.Auth.Logout(r.Context(), req.RefreshToken); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req changePasswordRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	if err := s.Auth.ChangePassword(r.Context(), id.UserID, req.CurrentPassword, req.NewPassword); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
