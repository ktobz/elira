package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"elira/internal/account"
	"elira/internal/auth"
	"elira/internal/config"
	"elira/internal/discovery"
	"elira/internal/httpapi"
	"elira/internal/matching"
	"elira/internal/media"
	"elira/internal/messaging"
	"elira/internal/notify"
	"elira/internal/payments"
	"elira/internal/platform/db"
	"elira/internal/platform/metrics"
	"elira/internal/platform/presence"
	"elira/internal/platform/ratelimit"
	"elira/internal/platform/token"
	"elira/internal/profile"
	"elira/internal/safety"
	"elira/internal/verification"
	"elira/internal/ws"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.ConnectWithPool(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	tokens, err := token.NewManager(cfg.JWTKeys, cfg.AccessTokenTTL)
	if err != nil {
		slog.Error("token manager", "err", err)
		os.Exit(1)
	}

	var hubBus ws.Bus
	var limiter ratelimit.Limiter = ratelimit.NewMemory()
	var presenceStore presence.Store = presence.NewMemory()
	if cfg.RedisURL != "" {
		if rl, err := ratelimit.NewRedis(ctx, cfg.RedisURL); err == nil {
			limiter = rl
			slog.Info("rate limiting on redis")
		} else {
			slog.Warn("redis unavailable for rate limiting; using in-memory", "err", err)
		}
		if ps, err := presence.NewRedis(ctx, cfg.RedisURL); err == nil {
			presenceStore = ps
			slog.Info("presence on redis")
		} else {
			slog.Warn("redis unavailable for presence; using in-memory", "err", err)
		}
		if bus, err := ws.NewRedisBus(ctx, cfg.RedisURL); err == nil {
			hubBus = bus
			slog.Info("websocket fan-out on redis")
		} else {
			slog.Warn("redis unavailable for websocket fan-out", "err", err)
		}
	}

	var provider payments.Provider
	switch cfg.PaymentProvider {
	case "paystack":
		provider = payments.NewPaystackProvider(cfg.PaystackSecretKey)
	default:
		provider = &payments.MockProvider{BaseURL: cfg.PublicBaseURL}
	}

	mediaSvc, err := media.New(cfg.MediaDir, cfg.PublicBase)
	if err != nil {
		slog.Error("media", "err", err)
		os.Exit(1)
	}

	reg := metrics.New()
	hub := ws.NewHub(presenceStore)
	if hubBus != nil {
		hub.EnableFanout(hubBus)
		hub.Start(ctx)
	}

	deps := httpapi.Deps{
		Cfg:          cfg,
		Pool:         pool,
		Tokens:       tokens,
		Limiter:      limiter,
		Presence:     presenceStore,
		Metrics:      reg,
		Media:        mediaSvc,
		Notify:       notify.NewService(pool),
		Hub:          hub,
		Auth:         auth.NewService(pool, tokens, cfg.RefreshTokenTTL),
		Profiles:     profile.NewService(pool),
		Discovery:    discovery.NewService(pool, presenceStore),
		Matching:     matching.NewService(pool, time.Duration(cfg.MatchWindowHours)*time.Hour),
		Messaging:    messaging.NewService(pool),
		Safety:       safety.NewService(pool, cfg.EvidenceKey, cfg.ReportSLA),
		Verification: verification.NewService(pool),
		Payments:     payments.NewService(pool, cfg, provider),
		Account:      account.NewServiceWithExports(pool, filepath.Join(cfg.MediaDir, "exports")),
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.New(deps),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      0, // WebSocket connections are long-lived.
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("elira api listening", "addr", cfg.HTTPAddr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		slog.Error("server error", "err", err)
		os.Exit(1)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
	slog.Info("server stopped")
}
