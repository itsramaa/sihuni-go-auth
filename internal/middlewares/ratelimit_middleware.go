package middlewares

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/itsramaa/sihuni-go-auth/pkg/logger"
	"go.uber.org/ratelimit"
)

// RateLimitMiddleware handles rate limiting for requests
type RateLimitMiddleware struct {
	limiter ratelimit.Limiter
	logger  *logger.Logger
}

// NewRateLimitMiddleware creates a new rate limit middleware instance
func NewRateLimitMiddleware(
	requestsPerSecond int,
	logger *logger.Logger,
) *RateLimitMiddleware {
	limiter := ratelimit.New(requestsPerSecond)

	return &RateLimitMiddleware{
		limiter: limiter,
		logger:  logger,
	}
}

// Limit applies rate limiting to the request
func (m *RateLimitMiddleware) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create a unique key for rate limiting (e.g., using client IP)
		key := c.ClientIP()

		// Attempt to acquire a token
		now := time.Now()
		m.limiter.Take()

		// Optional: Log successful rate limit check
		m.logger.Info("Rate limit applied", map[string]interface{}{
			"timestamp": now,
			"client_ip": key,
		})

		c.Next()
	}
}
