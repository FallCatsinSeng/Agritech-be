package middleware

import (
	"fmt"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// JWTMiddleware validates JWT tokens
func JWTMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get token from header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"error":   "Missing authorization header",
			})
		}

		// Extract token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid authorization format. Use: Bearer <token>",
			})
		}

		tokenString := parts[1]

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Validate algorithm
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("invalid signing method")
			}
			return []byte(getJWTSecret()), nil
		})

		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"error":   fmt.Sprintf("Invalid token: %v", err),
			})
		}

		if !token.Valid {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"error":   "Token is not valid",
			})
		}

		// Extract claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Set user_id and role to context
			if userID, exists := claims["user_id"]; exists {
				c.Locals("user_id", fmt.Sprintf("%v", userID))
			}
			if role, exists := claims["role"]; exists {
				c.Locals("role", fmt.Sprintf("%v", role))
			}
		} else {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"error":   "Failed to extract claims from token",
			})
		}

		return c.Next()
	}
}

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "default-secret-change-in-production"
	}
	return secret
}
