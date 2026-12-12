
package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count       int
	windowStart time.Time
}

var (
	rateLimitMu  sync.Mutex
	rateLimitMap = make(map[string]rateLimitEntry)
)

// RateLimit limits requests from each IP address
// separately for each route.
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		if err != nil {
			ip = c.Request.RemoteAddr
		}

		// Create a separate key for each route and IP.
		key := c.FullPath() + "|" + ip

		now := time.Now()

		rateLimitMu.Lock()

		// Remove expired entries.
		for storedKey, entry := range rateLimitMap {
			if now.Sub(entry.windowStart) >= window {
				delete(rateLimitMap, storedKey)
			}
		}

		entry, exists := rateLimitMap[key]

		if !exists || now.Sub(entry.windowStart) >= window {
			entry = rateLimitEntry{
				count:       0,
				windowStart: now,
			}
		}

		// Reject requests exceeding the limit.
		if entry.count >= maxRequests {
			retryAfter := int(
				time.Until(entry.windowStart.Add(window)).Seconds(),
			) + 1

			rateLimitMu.Unlock()

			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "Too many requests. Please try again later.",
				"retry_after": retryAfter,
			})
			return
		}

		entry.count++
		rateLimitMap[key] = entry

		rateLimitMu.Unlock()

		c.Next()
	}
}
