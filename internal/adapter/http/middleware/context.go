package middleware

import "github.com/gin-gonic/gin"

type contextKey string

const userIDKey contextKey = "user_id"

func SetUserID(c *gin.Context, userID string) {
    c.Set(string(userIDKey), userID)
}

func UserID(c *gin.Context) (string, bool) {
    val, ok := c.Get(string(userIDKey))
    if !ok {
        return "", false
    }
    id, ok := val.(string)
    return id, ok
}
