package middleware

import (
    "time"

    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func Logging(logger *zap.Logger) gin.HandlerFunc {
    if logger == nil {
        logger = zap.NewNop()
    }

    return func(c *gin.Context) {
        start := time.Now()
        c.Next()

        latency := time.Since(start)
        status := c.Writer.Status()
        method := c.Request.Method
        path := c.Request.URL.Path
        clientIP := c.ClientIP()

        requestID, _ := c.Get("request_id")

        logger.Info("http request",
            zap.Int("status", status),
            zap.String("method", method),
            zap.String("path", path),
            zap.String("client_ip", clientIP),
            zap.Duration("latency", latency),
            zap.Any("request_id", requestID),
        )
    }
}
