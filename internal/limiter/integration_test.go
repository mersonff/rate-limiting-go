package limiter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestIntegration_RateLimiting tests the complete rate limiting flow
func TestIntegration_RateLimiting(t *testing.T) {
	// Create limiter with test configuration
	config := LimiterConfig{
		IPRequestsPerSecond:       5,
		IPBlockDurationSeconds:    60,
		TokenRequestsPerSecond:    10,
		TokenBlockDurationSeconds: 60,
	}

	// Test 1: IP-based rate limiting
	t.Run("IP Rate Limiting", func(t *testing.T) {
		store := NewMockStore()
		limiter := NewLimiter(config, store)

		// Create Gin router with middleware
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.Use(func(c *gin.Context) {
			// Simulate middleware behavior
			ip := ExtractIP(c.Request)
			token := ExtractToken(c.Request)

			allowed, err := limiter.CheckRequest(c.Request.Context(), ip, token)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				c.Abort()
				return
			}

			if !allowed {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error": "you have reached the maximum number of requests or actions allowed within a certain time frame",
				})
				c.Abort()
				return
			}

			c.Next()
		})

		// Add test endpoint
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Make 6 requests (limit is 5)
		for i := 0; i < 6; i++ {
			req, _ := http.NewRequest("GET", "/test", nil)
			req.Header.Set("X-Forwarded-For", "192.168.1.100")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if i < 5 {
				// First 5 requests should be allowed
				if w.Code != http.StatusOK {
					t.Errorf("Request %d: expected 200, got %d", i+1, w.Code)
				}
			} else {
				// 6th request should be blocked
				if w.Code != http.StatusTooManyRequests {
					t.Errorf("Request %d: expected 429, got %d", i+1, w.Code)
				}
			}
		}
	})

	// Test 2: Token-based rate limiting
	t.Run("Token Rate Limiting", func(t *testing.T) {
		store := NewMockStore()
		limiter := NewLimiter(config, store)

		// Create Gin router with middleware
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.Use(func(c *gin.Context) {
			// Simulate middleware behavior
			ip := ExtractIP(c.Request)
			token := ExtractToken(c.Request)

			allowed, err := limiter.CheckRequest(c.Request.Context(), ip, token)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				c.Abort()
				return
			}

			if !allowed {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error": "you have reached the maximum number of requests or actions allowed within a certain time frame",
				})
				c.Abort()
				return
			}

			c.Next()
		})

		// Add test endpoint
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Make 11 requests with token (limit is 10)
		for i := 0; i < 11; i++ {
			req, _ := http.NewRequest("GET", "/test", nil)
			req.Header.Set("X-Forwarded-For", "192.168.1.200")
			req.Header.Set("API_KEY", "test-token-123")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if i < 10 {
				// First 10 requests should be allowed
				if w.Code != http.StatusOK {
					t.Errorf("Request %d: expected 200, got %d", i+1, w.Code)
				}
			} else {
				// 11th request should be blocked
				if w.Code != http.StatusTooManyRequests {
					t.Errorf("Request %d: expected 429, got %d", i+1, w.Code)
				}
			}
		}
	})

	// Test 3: Token overrides IP limit
	t.Run("Token Overrides IP", func(t *testing.T) {
		store := NewMockStore()
		limiter := NewLimiter(config, store)

		// Create Gin router with middleware
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.Use(func(c *gin.Context) {
			// Simulate middleware behavior
			ip := ExtractIP(c.Request)
			token := ExtractToken(c.Request)

			allowed, err := limiter.CheckRequest(c.Request.Context(), ip, token)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				c.Abort()
				return
			}

			if !allowed {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error": "you have reached the maximum number of requests or actions allowed within a certain time frame",
				})
				c.Abort()
				return
			}

			c.Next()
		})

		// Add test endpoint
		router.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "success"})
		})

		// Use same IP but different token
		for i := 0; i < 3; i++ {
			req, _ := http.NewRequest("GET", "/test", nil)
			req.Header.Set("X-Forwarded-For", "192.168.1.100") // Same IP as test 1
			req.Header.Set("API_KEY", "different-token")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Should be allowed because token has higher limit
			if w.Code != http.StatusOK {
				t.Errorf("Request %d: expected 200, got %d", i+1, w.Code)
			}
		}
	})
}

// TestIntegration_Blocking tests the blocking mechanism
func TestIntegration_Blocking(t *testing.T) {
	store := NewMockStore()

	config := LimiterConfig{
		IPRequestsPerSecond:       2,
		IPBlockDurationSeconds:    60,
		TokenRequestsPerSecond:    5,
		TokenBlockDurationSeconds: 60,
	}

	limiter := NewLimiter(config, store)

	// Test IP blocking
	t.Run("IP Blocking", func(t *testing.T) {
		ip := "192.168.1.50"

		// Exceed limit to trigger blocking
		for i := 0; i < 3; i++ {
			allowed, err := limiter.CheckRequest(context.Background(), ip, "")
			if err != nil {
				t.Fatalf("Error checking request: %v", err)
			}

			if i < 2 {
				// First 2 should be allowed
				if !allowed {
					t.Errorf("Request %d: should be allowed", i+1)
				}
			} else {
				// 3rd should be blocked
				if allowed {
					t.Errorf("Request %d: should be blocked", i+1)
				}
			}
		}

		// Check if IP is blocked
		isBlocked, err := store.IsBlocked(context.Background(), "blocked_ip:"+ip)
		if err != nil {
			t.Fatalf("Error checking if IP is blocked: %v", err)
		}

		if !isBlocked {
			t.Error("IP should be blocked")
		}
	})

	// Test token blocking
	t.Run("Token Blocking", func(t *testing.T) {
		token := "block-test-token"

		// Exceed limit to trigger blocking
		for i := 0; i < 6; i++ {
			allowed, err := limiter.CheckRequest(context.Background(), "192.168.1.60", token)
			if err != nil {
				t.Fatalf("Error checking request: %v", err)
			}

			if i < 5 {
				// First 5 should be allowed
				if !allowed {
					t.Errorf("Request %d: should be allowed", i+1)
				}
			} else {
				// 6th should be blocked
				if allowed {
					t.Errorf("Request %d: should be blocked", i+1)
				}
			}
		}

		// Check if token is blocked
		isBlocked, err := store.IsBlocked(context.Background(), "blocked_token:"+token)
		if err != nil {
			t.Fatalf("Error checking if token is blocked: %v", err)
		}

		if !isBlocked {
			t.Error("Token should be blocked")
		}
	})
}

// TestIntegration_Extraction tests IP and token extraction
func TestIntegration_Extraction(t *testing.T) {
	t.Run("IP Extraction", func(t *testing.T) {
		tests := []struct {
			name       string
			headers    map[string]string
			remoteAddr string
			expected   string
		}{
			{
				name: "X-Forwarded-For",
				headers: map[string]string{
					"X-Forwarded-For": "10.0.0.1, 192.168.1.1",
				},
				expected: "10.0.0.1",
			},
			{
				name: "X-Real-IP",
				headers: map[string]string{
					"X-Real-IP": "172.16.0.1",
				},
				expected: "172.16.0.1",
			},
			{
				name:       "RemoteAddr",
				remoteAddr: "192.168.1.100:12345",
				expected:   "192.168.1.100",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				req, _ := http.NewRequest("GET", "/", nil)
				for key, value := range tt.headers {
					req.Header.Set(key, value)
				}
				req.RemoteAddr = tt.remoteAddr

				result := ExtractIP(req)
				if result != tt.expected {
					t.Errorf("Expected %s, got %s", tt.expected, result)
				}
			})
		}
	})

	t.Run("Token Extraction", func(t *testing.T) {
		tests := []struct {
			name     string
			headers  map[string]string
			expected string
		}{
			{
				name: "Simple Token",
				headers: map[string]string{
					"API_KEY": "simple-token",
				},
				expected: "simple-token",
			},
			{
				name: "Bearer Token",
				headers: map[string]string{
					"API_KEY": "Bearer bearer-token",
				},
				expected: "bearer-token",
			},
			{
				name:     "No Token",
				headers:  map[string]string{},
				expected: "",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				req, _ := http.NewRequest("GET", "/", nil)
				for key, value := range tt.headers {
					req.Header.Set(key, value)
				}

				result := ExtractToken(req)
				if result != tt.expected {
					t.Errorf("Expected %s, got %s", tt.expected, result)
				}
			})
		}
	})
}
