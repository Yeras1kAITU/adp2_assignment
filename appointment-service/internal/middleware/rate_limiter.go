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

	// Test connection
	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RateLimiter{
		redis:  client,
		limit:  rpm,
		window: time.Minute,
	}, nil
}

func (r *RateLimiter) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Get client IP from context (you can extract from gRPC metadata)
		// For simplicity, we use a fixed identifier
		clientIP := "client"

		// Sliding window counter
		key := fmt.Sprintf("ratelimit:%s:%d", clientIP, time.Now().Unix()/int64(r.window.Seconds()))

		count, err := r.redis.Incr(ctx, key).Result()
		if err != nil {
			// Redis error - log but allow request (fail open)
			return handler(ctx, req)
		}

		// Set expiry on first request
		if count == 1 {
			r.redis.Expire(ctx, key, r.window)
		}

		if count > int64(r.limit) {
			return nil, status.Errorf(codes.ResourceExhausted,
				"Rate limit exceeded: %d requests per minute. Please try again later.", r.limit)
		}

		return handler(ctx, req)
	}
}
