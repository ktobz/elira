package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"elira/internal/platform/apperr"
)

type Error struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

type errorEnvelope struct {
	Error Error `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// WriteErr maps typed domain errors to stable HTTP responses. Unknown errors
// are logged and collapsed to a generic 500 so internals never leak.
func WriteErr(w http.ResponseWriter, r *http.Request, err error) {
	status, code, msg := http.StatusInternalServerError, "internal", "internal error"
	if e, ok := apperr.As(err); ok {
		switch e.Kind {
		case apperr.KindValidation:
			status, code, msg = http.StatusUnprocessableEntity, e.Code, e.Message
		case apperr.KindUnauthorized:
			status, code, msg = http.StatusUnauthorized, e.Code, e.Message
		case apperr.KindForbidden:
			status, code, msg = http.StatusForbidden, e.Code, e.Message
		case apperr.KindNotFound:
			status, code, msg = http.StatusNotFound, e.Code, e.Message
		case apperr.KindConflict:
			status, code, msg = http.StatusConflict, e.Code, e.Message
		case apperr.KindRateLimited:
			status, code, msg = http.StatusTooManyRequests, e.Code, e.Message
		default:
			slog.ErrorContext(r.Context(), "request failed", "err", err, "request_id", RequestIDFrom(r.Context()))
		}
	} else {
		slog.ErrorContext(r.Context(), "unhandled error", "err", err, "request_id", RequestIDFrom(r.Context()))
	}
	WriteJSON(w, status, errorEnvelope{Error: Error{Code: code, Message: msg, RequestID: RequestIDFrom(r.Context())}})
}

// Decode reads a strictly validated JSON body. Unknown fields and oversized
// payloads are rejected before they reach a service.
func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return apperr.Validation("body_too_large", "request body exceeds 1MB")
		}
		if errors.Is(err, io.EOF) {
			return apperr.Validation("empty_body", "request body is required")
		}
		return apperr.Wrap(apperr.KindValidation, "invalid_json", "request body is not valid JSON", err)
	}
	if dec.More() {
		return apperr.Validation("invalid_json", "request body must contain a single JSON object")
	}
	return nil
}
