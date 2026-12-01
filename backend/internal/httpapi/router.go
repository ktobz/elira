package httpapi

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/account"
	"elira/internal/auth"
	"elira/internal/config"
	"elira/internal/discovery"
	"elira/internal/matching"
	"elira/internal/media"
	"elira/internal/messaging"
	"elira/internal/notify"
	"elira/internal/payments"
	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
	"elira/internal/platform/metrics"
	"elira/internal/platform/presence"
	"elira/internal/platform/ratelimit"
	"elira/internal/platform/token"
	"elira/internal/profile"
	"elira/internal/safety"
	"elira/internal/verification"
	"elira/internal/webui"
	"elira/internal/ws"
)

type Deps struct {
	Cfg          *config.Config
	Pool         *pgxpool.Pool
	Tokens       *token.Manager
	Limiter      ratelimit.Limiter
	Presence     presence.Store
	Metrics      *metrics.Registry
	Media        *media.Service
	Notify       *notify.Service
	Hub          *ws.Hub
	Auth         *auth.Service
	Profiles     *profile.Service
	Discovery    *discovery.Service
	Matching     *matching.Service
	Messaging    *messaging.Service
	Safety       *safety.Service
	Verification *verification.Service
	Payments     *payments.Service
	Account      *account.Service
}

type Server struct {
	Deps
}

func New(d Deps) http.Handler {
	s := &Server{Deps: d}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.health)

	authLimiter := httpx.RateLimit(d.Limiter, d.Cfg.RateAuthPerMin, time.Minute,
		func(r *http.Request) string { return "auth:" + httpx.IPKey(r) })
	mux.Handle("POST /v1/auth/register", httpx.Chain(httpx.Adapt(s.register), authLimiter))
	mux.Handle("POST /v1/auth/login", httpx.Chain(httpx.Adapt(s.login), authLimiter))
	mux.Handle("POST /v1/auth/refresh", httpx.Chain(httpx.Adapt(s.refresh), authLimiter))

	mux.Handle("POST /v1/media", s.write(s.uploadMedia))
	mux.Handle("POST /v1/media/voice", s.write(s.uploadVoice))
	mux.HandleFunc("GET /media/{name}", s.serveMedia)

	mux.Handle("GET /v1/settings/notifications", s.read(s.getNotificationPrefs))
	mux.Handle("PATCH /v1/settings/notifications", s.write(s.updateNotificationPrefs))

	mux.Handle("POST /v1/auth/logout", s.write(s.logout))
	mux.Handle("POST /v1/auth/change-password", s.write(s.changePassword))

	mux.Handle("GET /v1/profile", s.read(s.getProfile))
	mux.Handle("PUT /v1/profile", s.write(s.putProfile))
	mux.Handle("PATCH /v1/profile/settings", s.write(s.patchProfileSettings))

	mux.Handle("GET /v1/discovery", s.read(s.discoveryFeed))

	mux.Handle("POST /v1/interactions", s.write(s.interact))
	mux.Handle("GET /v1/matches", s.read(s.listMatches))
	mux.Handle("GET /v1/beeline", s.read(s.beeline))

	mux.Handle("GET /v1/conversations", s.read(s.listConversations))
	mux.Handle("GET /v1/conversations/{id}/messages", s.read(s.messageHistory))
	mux.Handle("POST /v1/conversations/{id}/messages", s.write(s.sendMessage))
	mux.Handle("POST /v1/conversations/{id}/read", s.write(s.markRead))
	mux.Handle("GET /v1/messages/sync", s.read(s.syncMessages))
	mux.Handle("DELETE /v1/messages/{id}", s.write(s.tombstoneMessage))

	mux.Handle("POST /v1/safety/report", s.write(s.report))
	mux.Handle("POST /v1/safety/block", s.write(s.block))
	mux.Handle("DELETE /v1/safety/block/{id}", s.write(s.unblock))
	mux.Handle("GET /v1/safety/blocked", s.read(s.listBlocked))

	mux.Handle("POST /v1/verification/submit", s.write(s.submitVerification))
	mux.Handle("GET /v1/verification/status", s.read(s.verificationStatus))

	mux.Handle("POST /v1/payments/checkout", s.write(s.checkout))
	mux.Handle("GET /v1/payments/subscription", s.read(s.getSubscription))
	mux.Handle("POST /v1/payments/cancel", s.write(s.cancelSubscription))
	mux.Handle("POST /v1/payments/restore", s.write(s.restorePurchases))
	mux.HandleFunc("POST /v1/payments/webhook/{provider}", s.paymentWebhook)
	mux.HandleFunc("GET /v1/payments/mock/pay", s.mockPayPage)

	mux.Handle("POST /v1/account/export", s.write(s.requestExport))
	mux.Handle("GET /v1/account/exports", s.read(s.listExports))
	mux.Handle("GET /v1/account/exports/{id}/download", s.read(s.downloadExport))
	mux.Handle("POST /v1/account/pause", s.write(s.pauseAccount))
	mux.Handle("POST /v1/account/resume", s.write(s.resumeAccount))
	mux.Handle("DELETE /v1/account", s.write(s.deleteAccount))

	mux.HandleFunc("GET /v1/ws", s.websocket)

	mux.Handle("GET /v1/admin/reports", s.admin(httpx.Adapt(s.adminReportQueue)))
	mux.Handle("POST /v1/admin/reports/{id}/decision", s.admin(httpx.Adapt(s.adminReportDecision)))
	mux.Handle("GET /v1/admin/verification/queue", s.admin(http.HandlerFunc(httpx.Adapt(s.adminVerificationQueue).ServeHTTP)))
	mux.Handle("POST /v1/admin/verification/{id}/decision", s.admin(http.HandlerFunc(httpx.Adapt(s.adminVerificationDecision).ServeHTTP)))

	mux.Handle("POST /v1/dev/seed", s.admin(httpx.Adapt(s.devSeed)))
	mux.Handle("GET /metrics", d.Metrics.Handler())
	mux.Handle("GET /", webui.Handler())

	return httpx.Chain(mux,
		httpx.Recoverer,
		httpx.RequestID,
		httpx.Logger,
		httpx.CORS("*"),
		d.Metrics.Middleware,
	)
}

func (s *Server) read(h httpx.Handler) http.Handler {
	limiter := httpx.RateLimit(s.Limiter, s.Cfg.RateReadPerMin, time.Minute,
		func(r *http.Request) string { return "read:" + httpx.AccountKey(r) })
	return httpx.Chain(httpx.Adapt(h), httpx.RequireAuth(s.Tokens), limiter)
}

func (s *Server) write(h httpx.Handler) http.Handler {
	limiter := httpx.RateLimit(s.Limiter, s.Cfg.RateWritePerMin, time.Minute,
		func(r *http.Request) string { return "write:" + httpx.AccountKey(r) })
	return httpx.Chain(httpx.Adapt(h), httpx.RequireAuth(s.Tokens), limiter)
}

func (s *Server) admin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := s.Cfg.AdminToken
		got := r.Header.Get("X-Admin-Token")
		if expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(got)) != 1 {
			httpx.WriteErr(w, r, apperr.Forbidden("admin access required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) identity(r *http.Request) (token.Identity, error) {
	id, ok := httpx.IdentityFrom(r.Context())
	if !ok {
		return token.Identity{}, apperr.Unauthorized("authentication required")
	}
	return id, nil
}

func pathUUID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		return uuid.Nil, apperr.Validation("invalid_id", "invalid identifier in path")
	}
	return id, nil
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	status := http.StatusOK
	body := map[string]any{"status": "ok", "service": "elira-api"}
	if err := s.Pool.Ping(ctx); err != nil {
		status = http.StatusServiceUnavailable
		body["status"] = "degraded"
		body["database"] = "unavailable"
		slog.ErrorContext(r.Context(), "health: database ping failed", "err", err)
	}
	httpx.WriteJSON(w, status, body)
}

func (s *Server) websocket(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("token")
	if raw == "" {
		raw = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		httpx.WriteErr(w, r, apperr.Unauthorized("missing access token"))
		return
	}
	id, err := s.Tokens.Parse(raw)
	if err != nil {
		httpx.WriteErr(w, r, apperr.Unauthorized("invalid or expired access token"))
		return
	}
	s.Hub.ServeWS(w, r, id.UserID)
}
