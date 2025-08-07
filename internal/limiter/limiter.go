package limiter

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// RateLimiter interface defines the contract for rate limiting
type RateLimiter interface {
	IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
	Block(ctx context.Context, key string, duration time.Duration) error
	IsBlocked(ctx context.Context, key string) (bool, error)
}

// LimiterConfig holds the configuration for the rate limiter
type LimiterConfig struct {
	IPRequestsPerSecond       int
	IPBlockDurationSeconds    int
	TokenRequestsPerSecond    int
	TokenBlockDurationSeconds int
}

// Limiter implements the rate limiting logic
type Limiter struct {
	config LimiterConfig
	store  RateLimiter
}

// NewLimiter creates a new rate limiter instance
func NewLimiter(config LimiterConfig, store RateLimiter) *Limiter {
	return &Limiter{
		config: config,
		store:  store,
	}
}

// CheckRequest checks if a request is allowed based on IP and token
func (l *Limiter) CheckRequest(ctx context.Context, ip string, token string) (bool, error) {
	// Check if IP is blocked
	isBlocked, err := l.store.IsBlocked(ctx, fmt.Sprintf("blocked_ip:%s", ip))
	if err != nil {
		return false, fmt.Errorf("error checking IP block: %w", err)
	}
	if isBlocked {
		return false, nil
	}

	// Check if token is blocked
	if token != "" {
		isBlocked, err = l.store.IsBlocked(ctx, fmt.Sprintf("blocked_token:%s", token))
		if err != nil {
			return false, fmt.Errorf("error checking token block: %w", err)
		}
		if isBlocked {
			return false, nil
		}
	}

	// If token is provided, check token rate limit first (higher priority)
	if token != "" {
		tokenAllowed, err := l.store.IsAllowed(ctx, fmt.Sprintf("token:%s", token), l.config.TokenRequestsPerSecond, time.Second)
		if err != nil {
			return false, fmt.Errorf("error checking token rate limit: %w", err)
		}

		if !tokenAllowed {
			// Block token for the configured duration
			err = l.store.Block(ctx, fmt.Sprintf("blocked_token:%s", token), time.Duration(l.config.TokenBlockDurationSeconds)*time.Second)
			if err != nil {
				return false, fmt.Errorf("error blocking token: %w", err)
			}
			return false, nil
		}
		// If token is provided and allowed, return true (token overrides IP limit)
		return true, nil
	}

	// Check IP rate limit (only if no token or token not provided)
	ipAllowed, err := l.store.IsAllowed(ctx, fmt.Sprintf("ip:%s", ip), l.config.IPRequestsPerSecond, time.Second)
	if err != nil {
		return false, fmt.Errorf("error checking IP rate limit: %w", err)
	}

	if !ipAllowed {
		// Block IP for the configured duration
		err = l.store.Block(ctx, fmt.Sprintf("blocked_ip:%s", ip), time.Duration(l.config.IPBlockDurationSeconds)*time.Second)
		if err != nil {
			return false, fmt.Errorf("error blocking IP: %w", err)
		}
		return false, nil
	}

	return true, nil
}

// ExtractToken extracts the API key from the request headers
func ExtractToken(r *http.Request) string {
	apiKey := r.Header.Get("API_KEY")
	if apiKey == "" {
		return ""
	}

	// Remove any "Bearer " prefix if present
	apiKey = strings.TrimPrefix(apiKey, "Bearer ")
	return strings.TrimSpace(apiKey)
}

// ExtractIP extracts the client IP from the request
func ExtractIP(r *http.Request) string {
	// Check for X-Forwarded-For header (for proxy scenarios)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		if comma := strings.Index(xff, ","); comma != -1 {
			return strings.TrimSpace(xff[:comma])
		}
		return strings.TrimSpace(xff)
	}

	// Check for X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fallback to RemoteAddr
	if r.RemoteAddr != "" {
		// Remove port if present
		if colon := strings.LastIndex(r.RemoteAddr, ":"); colon != -1 {
			return r.RemoteAddr[:colon]
		}
		return r.RemoteAddr
	}

	return "unknown"
}
