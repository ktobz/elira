package presence

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Store tracks ephemeral online state. Presence is intentionally not durable:
// a missed heartbeat means offline, which is the correct product behaviour.
type Store interface {
	SetOnline(ctx context.Context, userID uuid.UUID, ttl time.Duration) error
	SetOffline(ctx context.Context, userID uuid.UUID) error
	IsOnline(ctx context.Context, userID uuid.UUID) bool
	Online(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]bool
}

type Memory struct {
	mu      sync.RWMutex
	expires map[uuid.UUID]time.Time
}

func NewMemory() *Memory { return &Memory{expires: make(map[uuid.UUID]time.Time)} }

func (m *Memory) SetOnline(_ context.Context, id uuid.UUID, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expires[id] = time.Now().Add(ttl)
	return nil
}

func (m *Memory) SetOffline(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.expires, id)
	return nil
}

func (m *Memory) IsOnline(_ context.Context, id uuid.UUID) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	exp, ok := m.expires[id]
	return ok && time.Now().Before(exp)
}

func (m *Memory) Online(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]bool {
	out := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		out[id] = m.IsOnline(ctx, id)
	}
	return out
}

type Redis struct {
	client *redis.Client
}

func NewRedis(ctx context.Context, url string) (*Redis, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &Redis{client: client}, nil
}

func key(id uuid.UUID) string { return "presence:" + id.String() }

func (r *Redis) SetOnline(ctx context.Context, id uuid.UUID, ttl time.Duration) error {
	return r.client.Set(ctx, key(id), "1", ttl).Err()
}

func (r *Redis) SetOffline(ctx context.Context, id uuid.UUID) error {
	return r.client.Del(ctx, key(id)).Err()
}

func (r *Redis) IsOnline(ctx context.Context, id uuid.UUID) bool {
	n, err := r.client.Exists(ctx, key(id)).Result()
	return err == nil && n == 1
}

func (r *Redis) Online(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]bool {
	out := make(map[uuid.UUID]bool, len(ids))
	if len(ids) == 0 {
		return out
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = key(id)
	}
	pipe := r.client.Pipeline()
	cmds := make([]*redis.IntCmd, len(ids))
	for i, k := range keys {
		cmds[i] = pipe.Exists(ctx, k)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return out
	}
	for i, id := range ids {
		out[id] = cmds[i].Val() == 1
	}
	return out
}

func (r *Redis) Close() error { return r.client.Close() }
