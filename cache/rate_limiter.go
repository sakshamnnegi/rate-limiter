package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"rate-limiter/constants"
)

type RateLimiter struct {
	rdb *redis.Client
}

type Result struct {
	Allowed    bool
	RetryAfter int64
}

func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{rdb: rdb}
}

func (rl *RateLimiter) Allow(ctx context.Context, userID string) (Result, error) {
	key := constants.RateLimitKey(userID)
	window := time.Duration(constants.RateLimitWindowSeconds) * time.Second

	var (
		incrCmd *redis.IntCmd
		ttlCmd  *redis.DurationCmd
	)

	_, err := rl.rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		incrCmd = pipe.Incr(ctx, key)
		pipe.ExpireNX(ctx, key, window)
		ttlCmd = pipe.TTL(ctx, key)
		return nil
	})
	if err != nil {
		return Result{}, fmt.Errorf("rate limiter tx: %w", err)
	}

	current := incrCmd.Val()
	ttl := ttlCmd.Val()
	if ttl < 0 {
		ttl = window
	}

	retryAfter := int64(ttl.Seconds())
	if retryAfter < 0 {
		retryAfter = int64(window.Seconds())
	}

	allowed := current <= constants.MaxRequestsPerUserPerMinute
	return Result{
		Allowed:    allowed,
		RetryAfter: retryAfter,
	}, nil
}
