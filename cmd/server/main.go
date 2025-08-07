package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rate-limiting/internal/config"
	"rate-limiting/internal/limiter"
	"rate-limiting/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize Redis store
	redisStore, err := limiter.NewRedisStore(
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		log.Fatalf("Failed to initialize Redis store: %v", err)
	}
	defer redisStore.Close()

	// Initialize rate limiter
	limiterConfig := limiter.LimiterConfig{
		IPRequestsPerSecond:       cfg.RateLimit.IPRequestsPerSecond,
		IPBlockDurationSeconds:    cfg.RateLimit.IPBlockDurationSeconds,
		TokenRequestsPerSecond:    cfg.RateLimit.TokenRequestsPerSecond,
		TokenBlockDurationSeconds: cfg.RateLimit.TokenBlockDurationSeconds,
	}

	rateLimiter := limiter.NewLimiter(limiterConfig, redisStore)

	// Initialize Gin router
	router := gin.Default()

	// Add rate limiter middleware
	router.Use(middleware.RateLimiterMiddleware(rateLimiter))

	// Define routes
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message":   "Rate limiter is working!",
			"timestamp": time.Now().Unix(),
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
		})
	})

	router.POST("/api/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message":   "API endpoint reached successfully",
			"timestamp": time.Now().Unix(),
		})
	})

	// Create HTTP server
	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
