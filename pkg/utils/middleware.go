package utils

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// JWTMiddleware is a middleware that validates JWT tokens
func JWTMiddleware(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return UnauthorizedResponse(c, "Missing authorization header")
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return UnauthorizedResponse(c, "Invalid authorization header format")
		}

		tokenString := parts[1]

		// Validate token
		claims, err := ValidateJWT(tokenString, secret)
		if err != nil {
			return UnauthorizedResponse(c, "Invalid or expired token")
		}

		// Store user info in context
		c.Locals("userID", claims.UserID)
		c.Locals("email", claims.Email)

		return c.Next()
	}
}

// GetUserID extracts the user ID from the request context
func GetUserID(c *fiber.Ctx) (uint, error) {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return 0, fiber.NewError(fiber.StatusUnauthorized, "User ID not found in context")
	}
	return userID, nil
}
