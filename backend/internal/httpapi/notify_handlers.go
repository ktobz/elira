package httpapi

import (
	"net/http"

	"elira/internal/notify"
	"elira/internal/platform/httpx"
)

type quietHoursBody struct {
	Enabled *bool   `json:"enabled,omitempty"`
	Start   *string `json:"start,omitempty"`
	End     *string `json:"end,omitempty"`
}

type channelsBody struct {
	Push  *bool `json:"push,omitempty"`
	Email *bool `json:"email,omitempty"`
	SMS   *bool `json:"sms,omitempty"`
}

type notificationPrefsBody struct {
	QuietHours *quietHoursBody `json:"quiet_hours,omitempty"`
	Channels   *channelsBody   `json:"channels,omitempty"`
}

func (s *Server) getNotificationPrefs(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	prefs, err := s.Notify.Get(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"preferences": prefs})
	return nil
}

func (s *Server) updateNotificationPrefs(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var body notificationPrefsBody
	if err := httpx.Decode(w, r, &body); err != nil {
		return err
	}
	current, err := s.Notify.Get(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	next := notify.Prefs{QuietHours: current.QuietHours, Channels: current.Channels}
	if body.QuietHours != nil {
		if body.QuietHours.Enabled != nil {
			next.QuietHours.Enabled = *body.QuietHours.Enabled
		}
		if body.QuietHours.Start != nil {
			next.QuietHours.Start = *body.QuietHours.Start
		}
		if body.QuietHours.End != nil {
			next.QuietHours.End = *body.QuietHours.End
		}
	}
	if body.Channels != nil {
		if body.Channels.Push != nil {
			next.Channels.Push = *body.Channels.Push
		}
		if body.Channels.Email != nil {
			next.Channels.Email = *body.Channels.Email
		}
		if body.Channels.SMS != nil {
			next.Channels.SMS = *body.Channels.SMS
		}
	}
	updated, err := s.Notify.Update(r.Context(), id.UserID, next)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"preferences": updated})
	return nil
}
