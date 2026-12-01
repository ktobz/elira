package httpapi

import (
	"net/http"
	"strconv"

	"elira/internal/messaging"
	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
	"elira/internal/ws"
)

func (s *Server) listConversations(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	convs, err := s.Messaging.ListConversations(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": convs})
	return nil
}

func (s *Server) messageHistory(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	convID, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	q := r.URL.Query()
	var before int64
	if v := q.Get("before_seq"); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 0 {
			return apperr.Validation("invalid_before_seq", "before_seq must be a non-negative integer")
		}
		before = n
	}
	limit := 30
	if v := q.Get("limit"); v != "" {
		n, perr := strconv.Atoi(v)
		if perr != nil {
			return apperr.Validation("invalid_limit", "limit must be an integer")
		}
		limit = n
	}
	msgs, next, err := s.Messaging.History(r.Context(), id.UserID, convID, before, limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": msgs, "next_cursor": next})
	return nil
}

type sendMessageRequest struct {
	ClientMsgID      string `json:"client_msg_id"`
	ContentType      string `json:"content_type,omitempty"`
	Body             string `json:"body,omitempty"`
	MediaURL         string `json:"media_url,omitempty"`
	MediaDurationSec *int   `json:"media_duration_sec,omitempty"`
}

func (s *Server) sendMessage(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	convID, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	var req sendMessageRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	res, err := s.Messaging.Send(r.Context(), id.UserID, convID, messaging.SendInput{
		ClientMsgID: req.ClientMsgID, ContentType: req.ContentType, Body: req.Body,
		MediaURL: req.MediaURL, MediaDurationSec: req.MediaDurationSec,
	})
	if err != nil {
		return err
	}
	recipients := append(res.Recipients, id.UserID)
	s.Hub.Publish(recipients, ws.Event{Type: "message.created", ConversationID: convID, Message: res.Message})
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"message": res.Message})
	return nil
}

type markReadRequest struct {
	UpToSeq int64 `json:"up_to_seq"`
}

func (s *Server) markRead(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	convID, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	var req markReadRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	if req.UpToSeq < 0 {
		return apperr.Validation("invalid_seq", "up_to_seq must be non-negative")
	}
	if err := s.Messaging.MarkRead(r.Context(), id.UserID, convID, req.UpToSeq); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) syncMessages(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	convID, err := parseUUIDParam(q.Get("conversation_id"), "conversation_id")
	if err != nil {
		return err
	}
	var after int64
	if v := q.Get("after_seq"); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 0 {
			return apperr.Validation("invalid_after_seq", "after_seq must be a non-negative integer")
		}
		after = n
	}
	res, err := s.Messaging.Sync(r.Context(), id.UserID, convID, after)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, res)
	return nil
}

func (s *Server) tombstoneMessage(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	msgID, err := pathUUID(r, "id")
	if err != nil {
		return err
	}
	if err := s.Messaging.Tombstone(r.Context(), id.UserID, msgID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
