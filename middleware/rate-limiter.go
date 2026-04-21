package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"rate-limiter/cache"
	"rate-limiter/constants"
)

type rateLimitBody struct {
	UserID string `json:"user_id"`
}

func RateLimitRequests(rl *cache.RateLimiter, onBlocked func(ctx context.Context, userID string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

		var b rateLimitBody
		if err := json.Unmarshal(body, &b); err != nil || b.UserID == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Duration(constants.DefaultRateLimiterRedisTimeoutMs)*time.Millisecond)
		defer cancel()

		res, err := rl.Allow(ctx, b.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "rate limiter unavailable"})
			return
		}

		if !res.Allowed {
			if onBlocked != nil {
				_ = onBlocked(c.Request.Context(), b.UserID)
			}
			c.Header("Retry-After", strconv.FormatInt(res.RetryAfter, 10))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":               "rate limited",
				"retry_after_seconds": res.RetryAfter,
			})
			return
		}

		c.Next()
	}
}
