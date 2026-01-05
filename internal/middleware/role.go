package middleware

import (
	"agritech-backend/internal/entity"

	"github.com/gofiber/fiber/v2"
)

// RequireRole creates a middleware that checks if user has required role
func RequireRole(allowedRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get role from JWT claims (set by JWTMiddleware)
		userRole, ok := c.Locals("role").(string)
		if !ok {
			return c.Status(401).JSON(fiber.Map{
				"success": false,
				"error":   "Unauthorized: No role found",
			})
		}

		// Check if user's role is in allowed roles
		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				return c.Next()
			}
		}

		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "Forbidden: Insufficient permissions",
		})
	}
}

// RequireAdmin is a shorthand for admin-only endpoints
func RequireAdmin() fiber.Handler {
	return RequireRole(entity.RoleAdmin)
}

// RequirePetani is a shorthand for petani-only endpoints
func RequirePetani() fiber.Handler {
	return RequireRole(entity.RolePetani)
}

// RequireDriver is a shorthand for driver-only endpoints
func RequireDriver() fiber.Handler {
	return RequireRole(entity.RoleDriver)
}

// RequireBuyer is a shorthand for buyer-only endpoints
func RequireBuyer() fiber.Handler {
	return RequireRole(entity.RoleBuyer)
}

// RequireAuth is a combination of JWT validation (no specific role required)
// This is useful for endpoints that need authentication but accept any role
func RequireAuth() fiber.Handler {
	return JWTMiddleware()
}
