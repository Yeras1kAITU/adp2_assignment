package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RateLimiter struct {
	redis  *redis.Client
	limit  int
	window time.Duration
}

func NewRateLimiter(redisURL string, rpm int) (*RateLimiter, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(opt)

	return &RateLimiter{
		redis:  client,
		limit:  rpm,
		window: time.Minute,
	}, nil
}

func (r *RateLimiter) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		clientIP := "default"

		key := fmt.Sprintf("ratelimit:%s:%d", clientIP, time.Now().Unix()/int64(r.window.Seconds()))

		count, err := r.redis.Incr(ctx, key).Result()
		if err != nil {
			return handler(ctx, req)
		}

		if count == 1 {
			r.redis.Expire(ctx, key, r.window)
		}

		if count > int64(r.limit) {
			return nil, status.Errorf(codes.ResourceExhausted, "rate limit exceeded: %d requests per minute", r.limit)
		}

		return handler(ctx, req)
	}
}
