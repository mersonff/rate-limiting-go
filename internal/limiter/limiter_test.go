package limiter

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// MockStore implements RateLimiter interface for testing
type MockStore struct {
	counters map[string]int
	blocks   map[string]bool
}

func NewMockStore() *MockStore {
	return &MockStore{
		counters: make(map[string]int),
		blocks:   make(map[string]bool),
	}
}

func (ms *MockStore) IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	count := ms.counters[key]
	if count >= limit {
		return false, nil
	}
	ms.counters[key] = count + 1
	return true, nil
}

func (ms *MockStore) Block(ctx context.Context, key string, duration time.Duration) error {
	ms.blocks[key] = true
	return nil
}

func (ms *MockStore) IsBlocked(ctx context.Context, key string) (bool, error) {
	return ms.blocks[key], nil
}

func TestLimiter_CheckRequest(t *testing.T) {
	tests := []struct {
		name           string
		ip             string
		token          string
		config         LimiterConfig
		expectedResult bool
	}{
		{
			name:  "IP within limit",
			ip:    "192.168.1.1",
			token: "",
			config: LimiterConfig{
				IPRequestsPerSecond:       5,
				IPBlockDurationSeconds:    300,
				TokenRequestsPerSecond:    100,
				TokenBlockDurationSeconds: 300,
			},
			expectedResult: true,
		},
		{
			name:  "Token within limit",
			ip:    "192.168.1.1",
			token: "test-token",
			config: LimiterConfig{
				IPRequestsPerSecond:       5,
				IPBlockDurationSeconds:    300,
				TokenRequestsPerSecond:    100,
				TokenBlockDurationSeconds: 300,
			},
			expectedResult: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMockStore()
			limiter := NewLimiter(tt.config, store)

			result, err := limiter.CheckRequest(context.Background(), tt.ip, tt.token)
			if err != nil {
				t.Errorf("CheckRequest() error = %v", err)
				return
			}

			if result != tt.expectedResult {
				t.Errorf("CheckRequest() = %v, want %v", result, tt.expectedResult)
			}
		})
	}
}

func TestExtractToken(t *testing.T) {
	tests := []struct {
		name     string
		headers  map[string]string
		expected string
	}{
		{
			name: "Valid API key",
			headers: map[string]string{
				"API_KEY": "test-token-123",
			},
			expected: "test-token-123",
		},
		{
			name: "API key with Bearer prefix",
			headers: map[string]string{
				"API_KEY": "Bearer test-token-123",
			},
			expected: "test-token-123",
		},
		{
			name:     "No API key",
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
				t.Errorf("ExtractToken() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtractIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		expected   string
	}{
		{
			name: "X-Forwarded-For header",
			headers: map[string]string{
				"X-Forwarded-For": "192.168.1.100",
			},
			expected: "192.168.1.100",
		},
		{
			name: "X-Real-IP header",
			headers: map[string]string{
				"X-Real-IP": "10.0.0.1",
			},
			expected: "10.0.0.1",
		},
		{
			name:       "RemoteAddr",
			remoteAddr: "172.16.0.1:12345",
			expected:   "172.16.0.1",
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
				t.Errorf("ExtractIP() = %v, want %v", result, tt.expected)
			}
		})
	}
}
