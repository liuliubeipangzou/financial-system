package idempotency

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrLocked = errors.New("idempotency key is processing")

type Manager struct {
	redis *redis.Client
}

func New(redis *redis.Client) *Manager {
	return &Manager{redis: redis}
}

func (m *Manager) Lock(ctx context.Context, key string) (func(), error) {
	if key == "" {
		return func() {}, nil
	}
	lockKey := "idem:lock:" + key
	ok, err := m.redis.SetNX(ctx, lockKey, "1", 30*time.Second).Result()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrLocked
	}
	return func() {
		_ = m.redis.Del(context.Background(), lockKey).Err()
	}, nil
}
