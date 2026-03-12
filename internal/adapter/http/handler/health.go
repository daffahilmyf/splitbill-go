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

func (h *HealthHandler) Health(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *HealthHandler) Ready(c *gin.Context) {
    if h.ready != nil {
        if err := h.ready(c.Request.Context()); err != nil {
            c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
            return
        }
    }

    c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
