package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rate-limiter/core"
)

type StatsHandler struct {
	svc *core.Service
}

func NewStatsHandler(svc *core.Service) *StatsHandler {
	return &StatsHandler{svc: svc}
}

func (h *StatsHandler) GetStats(c *gin.Context) {
	stats, err := h.svc.GetAllStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": stats})
}
