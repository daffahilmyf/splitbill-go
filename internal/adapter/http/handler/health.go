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

func NewHealthHandler(ready ReadyChecker) *HealthHandler {
	return &HealthHandler{ready: ready}
}

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} HealthEnvelope
// @Success 200 {object} HealthEnvelope "{\"data\":{\"status\":\"ok\"}}"
// @Router /healthz [get]
func (h *HealthHandler) Health(c *gin.Context) {
	writeData(c, http.StatusOK, HealthResponse{Status: "ok"})
}

// Ready godoc
// @Summary Readiness check
// @Tags health
// @Produce json
// @Success 200 {object} HealthEnvelope
// @Success 200 {object} HealthEnvelope "{\"data\":{\"status\":\"ready\"}}"
// @Failure 503 {object} HealthEnvelope "{\"data\":{\"status\":\"not_ready\"}}"
// @Router /readyz [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	if h.ready != nil {
		if err := h.ready(c.Request.Context()); err != nil {
			writeData(c, http.StatusServiceUnavailable, HealthResponse{Status: "not_ready"})
			return
		}
	}

	writeData(c, http.StatusOK, HealthResponse{Status: "ready"})
}
