package jobqueue

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type IdempotencyStore struct {
	redis *redis.Client
	ttl   time.Duration
}

func NewIdempotencyStore(redisURL string) (*IdempotencyStore, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opt)

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &IdempotencyStore{
		redis: client,
		ttl:   24 * time.Hour,
	}, nil
}

func (s *IdempotencyStore) IsProcessed(ctx context.Context, key string) (bool, error) {
	exists, err := s.redis.Exists(ctx, "idempotency:"+key).Result()
	return exists > 0, err
}

func (s *IdempotencyStore) MarkProcessed(ctx context.Context, key string) error {
	return s.redis.Set(ctx, "idempotency:"+key, "done", s.ttl).Err()
}
