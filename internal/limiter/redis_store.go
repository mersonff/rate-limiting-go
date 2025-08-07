package limiter

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisStore implements RateLimiter interface using Redis
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore creates a new Redis store instance
func NewRedisStore(host, port, password string, db int) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStore{
		client: client,
	}, nil
}

// IsAllowed checks if a request is allowed based on the current count
func (rs *RedisStore) IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	// Use Redis pipeline for atomic operations
	pipe := rs.client.Pipeline()

	// Get current count
	getCmd := pipe.Get(ctx, key)

	// Set expiry for the key
	pipe.Expire(ctx, key, window)

	// Execute pipeline
	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return false, fmt.Errorf("error executing Redis pipeline: %w", err)
	}

	// Get the current count
	currentCount := 0
	if getCmd.Err() == nil {
		if countStr, err := getCmd.Result(); err == nil {
			if count, err := strconv.Atoi(countStr); err == nil {
				currentCount = count
			}
		}
	}

	// Check if limit is exceeded
	if currentCount >= limit {
		return false, nil
	}

	// Increment the counter
	newCount, err := rs.client.Incr(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("error incrementing counter: %w", err)
	}

	// Set expiry again in case it wasn't set before
	rs.client.Expire(ctx, key, window)

	return int(newCount) <= limit, nil
}

// Block blocks a key for the specified duration
func (rs *RedisStore) Block(ctx context.Context, key string, duration time.Duration) error {
	err := rs.client.Set(ctx, key, "blocked", duration).Err()
	if err != nil {
		return fmt.Errorf("error blocking key: %w", err)
	}
	return nil
}

// IsBlocked checks if a key is currently blocked
func (rs *RedisStore) IsBlocked(ctx context.Context, key string) (bool, error) {
	exists, err := rs.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("error checking if key exists: %w", err)
	}
	return exists > 0, nil
}

// Close closes the Redis connection
func (rs *RedisStore) Close() error {
	return rs.client.Close()
}
