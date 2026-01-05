package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimiter creates rate limiting middleware
// 100 requests per minute per IP for authenticated endpoints
// 50 requests per minute per IP for public endpoints
func RateLimiter(requestsPerMinute int) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        requestsPerMinute,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			// Use IP address as key
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "Rate limit exceeded. Please try again later.",
			})
		},
	})
}

// PublicRateLimiter for public endpoints (50 req/min)
func PublicRateLimiter() fiber.Handler {
	return RateLimiter(50)
}

// AuthRateLimiter for authenticated endpoints (100 req/min)
func AuthRateLimiter() fiber.Handler {
	return RateLimiter(100)
}
