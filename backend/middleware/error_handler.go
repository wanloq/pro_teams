package middleware

import (
    "github.com/gofiber/fiber/v2"
    "log"
)

// ErrorHandler is a middleware that handles errors and sends a consistent response.
func ErrorHandler() fiber.Handler {
    return func(c *fiber.Ctx) error {
        err := c.Next()
        if err != nil {
            log.Printf("Error: %v", err)
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "error": "Internal Server Error",
            })
        }
        return nil
    }
}