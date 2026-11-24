package handlers

import "github.com/gofiber/fiber/v2"

// HealthCheck handles GET /health and returns the service status.
func HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
	})
}
