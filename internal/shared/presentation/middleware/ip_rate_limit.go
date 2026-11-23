package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// ip_rate_limit.go — a small per-client-IP fixed-window limiter for public
// (unauthenticated) routes such as payment links. In-memory and per process:
// it blunts abuse from one address; it is not a distributed quota.

// IPRateLimit allows at most limit requests per window per client IP and
// answers 429 beyond it.
func IPRateLimit(limit int, window time.Duration) gin.HandlerFunc {
	type bucket struct {
		start time.Time
		count int
	}
	var (
		mu      sync.Mutex
		buckets = map[string]*bucket{}
		lastGC  = time.Now()
	)
	return func(c *gin.Context) {
		now := time.Now()
		ip := c.ClientIP()
		mu.Lock()
		if now.Sub(lastGC) > window {
			for k, b := range buckets {
				if now.Sub(b.start) > window {
					delete(buckets, k)
				}
			}
			lastGC = now
		}
		b := buckets[ip]
		if b == nil || now.Sub(b.start) > window {
			b = &bucket{start: now}
			buckets[ip] = b
		}
		b.count++
		over := b.count > limit
		mu.Unlock()
		if over {
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too Many Requests", "code": "rate_limited", "message": "Too many requests, try again shortly",
			})
			return
		}
		c.Next()
	}
}
