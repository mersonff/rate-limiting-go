package middleware

import (
	"net/http"
	"rate-limiting/internal/limiter"
	limiterpkg "rate-limiting/internal/limiter"

	"github.com/gin-gonic/gin"
)

// RateLimiterMiddleware creates a middleware that applies rate limiting
func RateLimiterMiddleware(limiter *limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract IP and token from request
		ip := limiterpkg.ExtractIP(c.Request)
		token := limiterpkg.ExtractToken(c.Request)

		// Check if request is allowed
		allowed, err := limiter.CheckRequest(c.Request.Context(), ip, token)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
			})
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

		// Continue to next handler
		c.Next()
	}
}
