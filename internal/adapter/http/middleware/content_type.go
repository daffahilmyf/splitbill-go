package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func EnforceJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			if c.Request.ContentLength == 0 {
				c.Next()
				return
			}
			ct := c.GetHeader("Content-Type")
			if !strings.HasPrefix(ct, "application/json") {
				c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{
					"error": gin.H{"code": "unsupported_media_type", "message": "Content-Type must be application/json"},
				})
				return
			}
		}

		c.Next()
	}
}
