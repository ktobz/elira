package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"elira/internal/account"
	"elira/internal/config"
	"elira/internal/platform/db"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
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

	acc := account.NewServiceWithExports(pool, filepath.Join(cfg.MediaDir, "exports"))
	outbox := time.NewTicker(2 * time.Second)
	defer outbox.Stop()
	purge := time.NewTicker(5 * time.Minute)
	defer purge.Stop()

	slog.Info("elira worker started")
	for {
		select {
		case <-ctx.Done():
			slog.Info("worker stopped")
			return
		case <-outbox.C:
			if err := processOutbox(ctx, pool, acc); err != nil {
				slog.Error("outbox", "err", err)
			}
		case <-purge.C:
			n, err := acc.PurgeDue(ctx, 100)
			if err != nil {
				slog.Error("account purge", "err", err)
			} else if n > 0 {
				slog.Info("accounts purged", "count", n)
			}
		}
	}
}

type event struct {
	id       string
	aggType  string
	aggID    string
	evType   string
	payload  []byte
	attempts int
}

func processOutbox(ctx context.Context, pool *pgxpool.Pool, acc *account.Service) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, aggregate_type, aggregate_id, event_type, payload, attempts
			FROM outbox_events
			WHERE processed_at IS NULL AND next_attempt_at <= NOW()
			ORDER BY created_at ASC
			LIMIT 50
			FOR UPDATE SKIP LOCKED`)
		if err != nil {
			return err
		}
		var events []event
		for rows.Next() {
			var e event
			if err := rows.Scan(&e.id, &e.aggType, &e.aggID, &e.evType, &e.payload, &e.attempts); err != nil {
				rows.Close()
				return err
			}
			events = append(events, e)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		for _, e := range events {
			if err := handleEvent(ctx, tx, e, acc); err != nil {
				backoff := time.Duration(1<<min(e.attempts, 10)) * time.Second
				if _, uerr := tx.Exec(ctx, `
					UPDATE outbox_events
					SET attempts = attempts + 1,
					    next_attempt_at = NOW() + ($2::bigint * interval '1 second')
					WHERE id = $1`, e.id, int64(backoff.Seconds())); uerr != nil {
					slog.Error("outbox retry update", "err", uerr, "id", e.id)
				}
				slog.Error("outbox event failed", "err", err, "id", e.id, "type", e.evType)
				continue
			}
			if _, err := tx.Exec(ctx, `UPDATE outbox_events SET processed_at = NOW() WHERE id = $1`, e.id); err != nil {
				return err
			}
		}
		return nil
	})
}

func handleEvent(ctx context.Context, tx pgx.Tx, e event, acc *account.Service) error {
	var meta map[string]any
	_ = json.Unmarshal(e.payload, &meta)

	switch e.evType {
	case "account.export.requested":
		exportID, err := uuid.Parse(e.aggID)
		if err != nil {
			return err
		}
		if err := acc.BuildExport(ctx, exportID); err != nil {
			return err
		}
	case "message.created":
		// Delivery to live sockets happens in-process at write time. The outbox
		// drives notifications (push/email) and analytics downstream.
		slog.Info("event: message.created", "conversation_id", e.aggID)
	case "match.created":
		slog.Info("event: match.created", "match_id", e.aggID, "meta", meta)
	case "safety.report.created":
		slog.Warn("event: safety.report.created", "report_id", e.aggID, "severity", meta["severity"])
	case "verification.decided":
		slog.Info("event: verification.decided", "submission_id", e.aggID, "approved", meta["approved"])
	default:
		slog.Info("event: unhandled", "type", e.evType, "id", e.aggID)
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
