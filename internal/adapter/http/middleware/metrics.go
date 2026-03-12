package middleware

import (
    "strconv"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/observability"
    "github.com/gin-gonic/gin"
)

func Metrics() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()

        duration := time.Since(start).Seconds()
        status := strconv.Itoa(c.Writer.Status())
        path := c.FullPath()
        if path == "" {
            path = c.Request.URL.Path
        }

        observability.HTTPRequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
        observability.HTTPRequestDuration.WithLabelValues(c.Request.Method, path, status).Observe(duration)
    }
}
