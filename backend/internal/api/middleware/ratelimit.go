package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiterConfig holds configuration for a rate limiter.
type RateLimiterConfig struct {
	// RequestsPerWindow is the maximum number of requests allowed in the window.
	RequestsPerWindow int
	// Window is the time window for rate limiting.
	Window time.Duration
	// KeyFunc extracts the rate limit key from the request (e.g., IP address).
	KeyFunc func(*gin.Context) string
	// Message is the error message returned when rate limited.
	Message string
	// StatusCode is the HTTP status code returned when rate limited.
	StatusCode int
}

// DefaultAuthRateLimiterConfig returns a sensible default for auth endpoints:
// 5 requests per 15 minutes per IP.
func DefaultAuthRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerWindow: 5,
		Window:            15 * time.Minute,
		KeyFunc:           defaultKeyFunc,
		Message:           "Too many requests. Please try again later.",
		StatusCode:        http.StatusTooManyRequests,
	}
}

// defaultKeyFunc returns the client IP address as the rate limit key.
func defaultKeyFunc(c *gin.Context) string {
	return c.ClientIP()
}

// clientLimiter holds a rate limiter for a specific client.
type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter is a middleware that rate limits requests per client.
type RateLimiter struct {
	mu       sync.Mutex
	clients  map[string]*clientLimiter
	config   RateLimiterConfig
	stopChan chan struct{}
}

// NewRateLimiter creates a new rate limiter middleware.
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	rl := &RateLimiter{
		clients:  make(map[string]*clientLimiter),
		config:   config,
		stopChan: make(chan struct{}),
	}
	// Start cleanup goroutine
	go rl.cleanup()
	return rl
}

// cleanup periodically removes stale client limiters.
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.config.Window)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			rl.mu.Lock()
			cutoff := time.Now().Add(-rl.config.Window * 2)
			for key, cl := range rl.clients {
				if cl.lastSeen.Before(cutoff) {
					delete(rl.clients, key)
				}
			}
			rl.mu.Unlock()
		case <-rl.stopChan:
			return
		}
	}
}

// Stop stops the cleanup goroutine.
func (rl *RateLimiter) Stop() {
	close(rl.stopChan)
}

// Middleware returns a Gin handler that rate limits requests.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := rl.config.KeyFunc(c)
		if key == "" {
			key = "unknown"
		}

		rl.mu.Lock()
		cl, ok := rl.clients[key]
		if !ok {
			// Create new limiter: allow burst up to RequestsPerWindow, refill at rate of RequestsPerWindow/Window
			cl = &clientLimiter{
				limiter:  rate.NewLimiter(rate.Every(rl.config.Window/time.Duration(rl.config.RequestsPerWindow)), rl.config.RequestsPerWindow),
				lastSeen: time.Now(),
			}
			rl.clients[key] = cl
		}
		cl.lastSeen = time.Now()
		rl.mu.Unlock()

		if !cl.limiter.Allow() {
			c.Header("Retry-After", rl.config.Window.String())
			c.AbortWithStatusJSON(rl.config.StatusCode, gin.H{"error": rl.config.Message})
			return
		}

		c.Next()
	}
}
