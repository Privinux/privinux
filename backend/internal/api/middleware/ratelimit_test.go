package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterAllowsUpToLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config := DefaultAuthRateLimiterConfig()
	config.RequestsPerWindow = 3
	config.Window = time.Minute
	rl := NewRateLimiter(config)
	defer rl.Stop()

	r := gin.New()
	r.GET("/test", rl.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// First 3 requests should succeed
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i+1, w.Code)
		}
	}
}

func TestRateLimiterBlocksExcessRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config := DefaultAuthRateLimiterConfig()
	config.RequestsPerWindow = 3
	config.Window = time.Minute
	rl := NewRateLimiter(config)
	defer rl.Stop()

	r := gin.New()
	r.GET("/test", rl.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// First 3 requests should succeed
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i+1, w.Code)
		}
	}

	// 4th request should be rate limited
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("4th request: expected 429, got %d: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Retry-After") == "" {
		t.Errorf("expected Retry-After header")
	}
}

func TestRateLimiterSeparateClients(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config := DefaultAuthRateLimiterConfig()
	config.RequestsPerWindow = 2
	config.Window = time.Minute
	rl := NewRateLimiter(config)
	defer rl.Stop()

	r := gin.New()
	r.GET("/test", rl.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Client 1 makes 2 requests
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("client 1 request %d: expected 200, got %d", i+1, w.Code)
		}
	}

	// Client 2 makes 2 requests (should succeed, separate limit)
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "192.168.1.2:12345"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("client 2 request %d: expected 200, got %d", i+1, w.Code)
		}
	}

	// Client 1's 3rd request should be blocked
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("client 1 3rd request: expected 429, got %d", w.Code)
	}
}

func TestRateLimiterCustomKeyFunc(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config := DefaultAuthRateLimiterConfig()
	config.RequestsPerWindow = 2
	config.Window = time.Minute
	config.KeyFunc = func(c *gin.Context) string {
		// Use a custom header as the key
		return c.GetHeader("X-API-Key")
	}
	rl := NewRateLimiter(config)
	defer rl.Stop()

	r := gin.New()
	r.GET("/test", rl.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Same IP, different API keys should have separate limits
	for _, key := range []string{"key1", "key2"} {
		for i := 0; i < 2; i++ {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("X-API-Key", key)
			req.RemoteAddr = "192.168.1.1:12345"
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("key %s request %d: expected 200, got %d", key, i+1, w.Code)
			}
		}
		// 3rd request with same key should be blocked
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-API-Key", key)
		req.RemoteAddr = "192.168.1.1:12345"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusTooManyRequests {
			t.Errorf("key %s 3rd request: expected 429, got %d", key, w.Code)
		}
	}
}

func TestRateLimiterCleanup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config := DefaultAuthRateLimiterConfig()
	config.RequestsPerWindow = 2
	config.Window = 10 * time.Millisecond // Short window for test
	rl := NewRateLimiter(config)
	defer rl.Stop()

	r := gin.New()
	r.GET("/test", rl.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Make a request
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("initial request: expected 200, got %d", w.Code)
	}

	// Wait for cleanup to run (window * 2)
	time.Sleep(25 * time.Millisecond)

	// The client should be cleaned up, so a new request should succeed
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("after cleanup: expected 200, got %d", w.Code)
	}
}
