package middleware

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/wanloq/pro-teams/utils" // Updated import path
)

// AuthMiddleware checks for a valid JWT token in the request headers
func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get the token from the Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Authorization header is missing",
			})
		}

		// Split the header to get the token
		token := strings.Split(authHeader, "Bearer ")[1]
		if token == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Bearer token is missing",
			})
		}

		// Validate the token
		claims, err := utils.ValidateToken(token)
		if err != nil {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid or expired token",
			})
		}

		// Set the user ID in the context for further use
		c.Locals("userID", claims.UserID)

		return c.Next()
	}
}
