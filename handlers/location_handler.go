package handlers

import (
	"strings"

	"github.com/agustin-Sanchez9/quemepongo-backend/services"
	"github.com/gofiber/fiber/v2"
)

// GetLocations handles GET /locations?q=<search_term> and returns matching cities/places.
func GetLocations(c *fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q"))
	if len([]rune(query)) < 2 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "El parametro de busqueda 'q' es requerido y debe tener al menos 2 caracteres",
		})
	}

	locations, err := services.SearchLocations(query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No se pudieron obtener las ubicaciones",
		})
	}

	return c.JSON(locations)
}
