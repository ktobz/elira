package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the process configuration. Everything is sourced from the
// environment so the same binary runs locally, in staging and in production.
type Config struct {
	Env           string
	HTTPAddr      string
	PublicBaseURL string

	DatabaseURL string
	DBMaxConns  int
	MediaDir    string
	MatchWindowHours int
	PublicBase  string
	RedisURL    string

	JWTKeys        [][]byte
	AccessTokenTTL time.Duration
	RefreshTokenTTL time.Duration

	PaymentProvider      string
	PaystackSecretKey     string
	PaystackWebhookSecret string
	Prices                Prices

	AdminToken    string
	EvidenceKey   []byte
	ReportSLA     map[string]time.Duration

	RateAuthPerMin  int
	RateWritePerMin int
	RateReadPerMin  int
}

type Prices struct {
	CuratedUSD   int64
	PreferredUSD int64
	CuratedNGN   int64
	PreferredNGN int64
}

func Load() (*Config, error) {
	c := &Config{
		Env:           env("APP_ENV", "development"),
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		PublicBaseURL: env("PUBLIC_BASE_URL", "http://localhost:8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://elira:elira@localhost:5432/elira?sslmode=disable"),
		DBMaxConns:    envInt("DB_MAX_CONNS", 50),
		MediaDir:      env("MEDIA_DIR", "./data/media"),
		MatchWindowHours: envInt("MATCH_WINDOW_HOURS", 24),
		PublicBase:    strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		RedisURL:      os.Getenv("REDIS_URL"),
		PaymentProvider:      env("PAYMENT_PROVIDER", "mock"),
		PaystackSecretKey:     os.Getenv("PAYSTACK_SECRET_KEY"),
		PaystackWebhookSecret: os.Getenv("PAYSTACK_WEBHOOK_SECRET"),
		AdminToken:     env("ADMIN_TOKEN", "dev-admin-token"),
		EvidenceKey:   []byte(env("EVIDENCE_KEY", "dev-evidence-key-32-bytes-long!!")),
		RateAuthPerMin:  envInt("RATE_AUTH_PER_MIN", 20),
		RateWritePerMin: envInt("RATE_WRITE_PER_MIN", 120),
		RateReadPerMin:  envInt("RATE_READ_PER_MIN", 600),
		Prices: Prices{
			CuratedUSD:   int64(envInt("PRICE_CURATED_USD_CENTS", 2900)),
			PreferredUSD: int64(envInt("PRICE_PREFERRED_USD_CENTS", 5900)),
			CuratedNGN:   int64(envInt("PRICE_CURATED_NGN_KOBO", 2500000)),
			PreferredNGN: int64(envInt("PRICE_PREFERRED_NGN_KOBO", 5000000)),
		},
		ReportSLA: map[string]time.Duration{
			"critical": dur("REPORT_SLA_CRITICAL", time.Hour),
			"high":     dur("REPORT_SLA_HIGH", 4*time.Hour),
			"normal":   dur("REPORT_SLA_NORMAL", 24*time.Hour),
		},
	}

	keys := strings.Split(env("JWT_KEYS", "dev-signing-key-change-me-please-32b"), ",")
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if len(k) < 16 {
			return nil, fmt.Errorf("JWT_KEYS: every key must be at least 16 bytes")
		}
		c.JWTKeys = append(c.JWTKeys, []byte(k))
	}
	var err error
	if c.AccessTokenTTL, err = time.ParseDuration(env("ACCESS_TOKEN_TTL", "15m")); err != nil {
		return nil, fmt.Errorf("ACCESS_TOKEN_TTL: %w", err)
	}
	if c.RefreshTokenTTL, err = time.ParseDuration(env("REFRESH_TOKEN_TTL", "720h")); err != nil {
		return nil, fmt.Errorf("REFRESH_TOKEN_TTL: %w", err)
	}
	if len(c.EvidenceKey) < 16 {
		return nil, fmt.Errorf("EVIDENCE_KEY must be at least 16 bytes")
	}
	return c, nil
}

func (c *Config) IsProd() bool { return c.Env == "production" }

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func dur(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
