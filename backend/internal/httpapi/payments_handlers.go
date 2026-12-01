package httpapi

import (
	"io"
	"net/http"
	"strings"

	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
)

type checkoutRequest struct {
	Tier           string `json:"tier"`
	Currency       string `json:"currency"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (s *Server) checkout(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req checkoutRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	key := req.IdempotencyKey
	if key == "" {
		key = r.Header.Get("Idempotency-Key")
	}
	res, err := s.Payments.Checkout(r.Context(), id.UserID, req.Tier, req.Currency, key)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, res)
	return nil
}

func (s *Server) getSubscription(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	sub, err := s.Payments.GetSubscription(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"subscription": sub})
	return nil
}

func (s *Server) cancelSubscription(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	sub, err := s.Payments.Cancel(r.Context(), id.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"subscription": sub})
	return nil
}

type restoreRequest struct {
	Provider string `json:"provider"`
	Receipt  string `json:"receipt"`
}

func (s *Server) restorePurchases(w http.ResponseWriter, r *http.Request) error {
	id, err := s.identity(r)
	if err != nil {
		return err
	}
	var req restoreRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		return err
	}
	sub, err := s.Payments.Restore(r.Context(), id.UserID, req.Provider, req.Receipt)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"subscription": sub})
	return nil
}

func (s *Server) paymentWebhook(w http.ResponseWriter, r *http.Request) {
	providerName := r.PathValue("provider")
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		httpx.WriteErr(w, r, apperr.Validation("invalid_body", "could not read webhook body"))
		return
	}
	signature := r.Header.Get("X-Paystack-Signature")
	if signature == "" {
		signature = r.Header.Get("X-Webhook-Signature")
	}
	if err := s.Payments.HandleWebhook(r.Context(), providerName, body, signature); err != nil {
		httpx.WriteErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"received": true})
}

func (s *Server) mockPayPage(w http.ResponseWriter, r *http.Request) {
	ref := strings.TrimSpace(r.URL.Query().Get("reference"))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`<!doctype html><html><head><title>ELIRA sandbox</title></head>
<body style="font-family:Georgia,serif;background:#FCF9F4;color:#1C1613;padding:40px">
<h1>Mock checkout</h1>
<p>Reference: <code>` + ref + `</code></p>
<p>This sandbox page stands in for the payment provider's hosted page.
POST a signed webhook to <code>/v1/payments/webhook/mock</code> to complete the charge.</p>
</body></html>`))
}
