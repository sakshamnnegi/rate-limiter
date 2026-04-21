package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rate-limiter/core"
)

type RequestHandler struct {
	svc *core.Service
}

func NewRequestHandler(svc *core.Service) *RequestHandler {
	return &RequestHandler{svc: svc}
}

func (h *RequestHandler) PostRequest(c *gin.Context) {
	var in core.RequestInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	if err := h.svc.RecordRequest(c.Request.Context(), in); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

