package router

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"rate-limiter/cache"
	"rate-limiter/core"
	"rate-limiter/handlers"
	"rate-limiter/middleware"
)

func NewRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	rdb := cache.NewRedisClientFromEnv()
	if err := cache.Ping(context.Background(), rdb); err != nil {
		log.Fatalf("%v", err)
	}

	svc := core.NewService(rdb)
	hReq := handlers.NewRequestHandler(svc)
	hStats := handlers.NewStatsHandler(svc)

	rl := cache.NewRateLimiter(rdb)
	router.POST("/request", middleware.RateLimitRequests(rl, nil), hReq.PostRequest)
	router.GET("/stats", hStats.GetStats)

	return router
}
