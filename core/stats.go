package core

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"rate-limiter/constants"
)

type UserStats struct {
	UserID      string `json:"user_id"`
	CurrentHits int64  `json:"current_hits"`
	TTLSeconds  int64  `json:"ttl_seconds"`
}

func (s *Service) GetAllStats(ctx context.Context) ([]UserStats, error) {
	var (
		cursor uint64
		out    []UserStats
	)

	pattern := constants.RateLimitKeyPattern()

	for {
		keys, next, err := s.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			return nil, fmt.Errorf("scan rate limit keys: %w", err)
		}

		for _, key := range keys {
			userID := strings.TrimPrefix(key, "rl:")
			val, err := s.rdb.Get(ctx, key).Result()
			if err != nil {
				continue
			}

			hits, _ := strconv.ParseInt(val, 10, 64)
			ttl, err := s.rdb.TTL(ctx, key).Result()
			if err != nil {
				ttl = 0
			}
			if ttl < 0 {
				ttl = 0
			}

			out = append(out, UserStats{
				UserID:      userID,
				CurrentHits: hits,
				TTLSeconds:  int64(ttl.Round(time.Second).Seconds()),
			})
		}

		cursor = next
		if cursor == 0 {
			break
		}
	}

	return out, nil
}
