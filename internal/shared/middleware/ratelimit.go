package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type ipEntry struct {
	mu         sync.Mutex
	timestamps []int64
}

var ipTable sync.Map

// RateLimit enforces a sliding-window rate limit per client IP.
func RateLimit(maxPerMinute int) gin.HandlerFunc {
	go cleanupLoop()
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now().UnixNano()
		cutoff := now - int64(time.Minute)

		v, _ := ipTable.LoadOrStore(ip, &ipEntry{})
		entry := v.(*ipEntry)

		entry.mu.Lock()
		valid := entry.timestamps[:0]
		for _, ts := range entry.timestamps {
			if ts > cutoff {
				valid = append(valid, ts)
			}
		}
		entry.timestamps = valid

		if len(entry.timestamps) >= maxPerMinute {
			entry.mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error":   "rate limit exceeded, please slow down",
			})
			c.Abort()
			return
		}
		entry.timestamps = append(entry.timestamps, now)
		entry.mu.Unlock()
		c.Next()
	}
}

func cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-time.Minute).UnixNano()
		ipTable.Range(func(k, v interface{}) bool {
			entry := v.(*ipEntry)
			entry.mu.Lock()
			valid := entry.timestamps[:0]
			for _, ts := range entry.timestamps {
				if ts > cutoff {
					valid = append(valid, ts)
				}
			}
			empty := len(valid) == 0
			entry.timestamps = valid
			entry.mu.Unlock()
			if empty {
				ipTable.Delete(k)
			}
			return true
		})
	}
}
