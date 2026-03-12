package middleware

import (
	"net/http"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

func Logging(logger *zap.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = zap.NewNop()
	}

	return func(c *gin.Context) {
		start := time.Now()

		requestID, _ := c.Get("request_id")
		if rid, ok := requestID.(string); ok && rid != "" {
			requestID = rid
		} else {
			requestID = nil
		}

		spanCtx := trace.SpanContextFromContext(c.Request.Context())
		traceID := ""
		spanID := ""
		if spanCtx.IsValid() {
			traceID = spanCtx.TraceID().String()
			spanID = spanCtx.SpanID().String()
		}

		reqLogger := logger.With(
			zap.Any("request_id", requestID),
			zap.String("trace_id", traceID),
			zap.String("span_id", spanID),
		)
		c.Set("logger", reqLogger)
		c.Request = c.Request.WithContext(logging.WithLogger(c.Request.Context(), reqLogger))

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := logging.RedactPII(c.Request.URL.Path)
		clientIP := c.ClientIP()

		if len(c.Errors) > 0 {
			errMsg := logging.RedactPII(c.Errors[0].Error())
			reqLogger = reqLogger.With(zap.String("error", errMsg))
		}

		msg := "http request"
		if status >= http.StatusInternalServerError {
			reqLogger.Error(msg,
				zap.Int("status", status),
				zap.String("method", method),
				zap.String("path", path),
				zap.String("client_ip", clientIP),
				zap.Duration("latency", latency),
			)
			return
		}
		if status >= http.StatusBadRequest {
			reqLogger.Warn(msg,
				zap.Int("status", status),
				zap.String("method", method),
				zap.String("path", path),
				zap.String("client_ip", clientIP),
				zap.Duration("latency", latency),
			)
			return
		}
		reqLogger.Info(msg,
			zap.Int("status", status),
			zap.String("method", method),
			zap.String("path", path),
			zap.String("client_ip", clientIP),
			zap.Duration("latency", latency),
		)
	}
}
