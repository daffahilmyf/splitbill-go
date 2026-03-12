package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReadyChecker func(ctx context.Context) error

type HealthHandler struct {
	ready ReadyChecker
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewHealthHandler(ready ReadyChecker) *HealthHandler {
	return &HealthHandler{ready: ready}
}

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /healthz [get]
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{Status: "ok"})
}

// Ready godoc
// @Summary Readiness check
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} HealthResponse
// @Router /readyz [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	if h.ready != nil {
		if err := h.ready(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, HealthResponse{Status: "not_ready"})
			return
		}
	}

	c.JSON(http.StatusOK, HealthResponse{Status: "ready"})
}
