package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/errcode"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	limit    rate.Limit
	burst    int
	mu       sync.Mutex
	visitors map[string]*visitor
}

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func NewRateLimiter(rps float64, burst int) *RateLimiter {
	if rps <= 0 {
		rps = 1
	}
	if burst <= 0 {
		burst = 1
	}

	rl := &RateLimiter{
		limit:    rate.Limit(rps),
		burst:    burst,
		visitors: make(map[string]*visitor),
	}

	go rl.cleanup(5 * time.Minute)
	return rl
}

func (rl *RateLimiter) Middleware(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := ""
		if keyFn != nil {
			key = keyFn(c)
		}
		if key == "" {
			key = c.ClientIP()
		}

		limiter := rl.getLimiter(key)
		if !limiter.Allow() {
			writeRateLimitError(c)
			return
		}

		c.Next()
	}
}

func (rl *RateLimiter) getLimiter(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, ok := rl.visitors[key]
	if !ok {
		limiter := rate.NewLimiter(rl.limit, rl.burst)
		rl.visitors[key] = &visitor{limiter: limiter, lastSeen: time.Now()}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

func (rl *RateLimiter) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for key, v := range rl.visitors {
			if time.Since(v.lastSeen) > interval {
				delete(rl.visitors, key)
			}
		}
		rl.mu.Unlock()
	}
}

func writeRateLimitError(c *gin.Context) {
	meta := gin.H{}
	if v, ok := c.Get("request_id"); ok {
		if rid, ok := v.(string); ok && rid != "" {
			meta["request_id"] = rid
		}
	}
	payload := gin.H{"error": gin.H{"code": errcode.CodeRateLimited, "message": errcode.MsgRateLimited}}
	if len(meta) > 0 {
		payload["meta"] = meta
	}
	c.AbortWithStatusJSON(http.StatusTooManyRequests, payload)
}

func RateLimitKeyUserOrIP(c *gin.Context) string {
	if uid, ok := UserID(c); ok && uid != "" {
		return uid
	}
	return c.ClientIP()
}
