package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type TokenVerifier interface {
	Verify(token string) (string, error)
}

func Auth(verifier TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		meta := gin.H{}
		if v, ok := c.Get("request_id"); ok {
			if rid, ok := v.(string); ok && rid != "" {
				meta["request_id"] = rid
			}
		}

		writeErr := func(status int, code, message string) {
			payload := gin.H{"error": gin.H{"code": code, "message": message}}
			if len(meta) > 0 {
				payload["meta"] = meta
			}
			c.AbortWithStatusJSON(status, payload)
		}

		if verifier == nil {
			writeErr(http.StatusInternalServerError, "internal", "auth verifier not configured")
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			writeErr(http.StatusUnauthorized, "unauthorized", "missing authorization")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeErr(http.StatusUnauthorized, "unauthorized", "invalid authorization")
			return
		}

		userID, err := verifier.Verify(parts[1])
		if err != nil {
			writeErr(http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}

		SetUserID(c, userID)
		c.Next()
	}
}
