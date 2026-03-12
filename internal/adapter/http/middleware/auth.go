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
        if verifier == nil {
            c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "auth verifier not configured"})
            return
        }

        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization"})
            return
        }

        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization"})
            return
        }

        userID, err := verifier.Verify(parts[1])
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
            return
        }

        SetUserID(c, userID)
        c.Next()
    }
}
