package handlers

import (
	"strconv"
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

// GetReverseLocation handles GET /locations/reverse?latitude=<lat>&longitude=<lon>
// and resolves coordinates into a locality name using Nominatim.
func GetReverseLocation(c *fiber.Ctx) error {
	latStr := strings.TrimSpace(c.Query("latitude"))
	lonStr := strings.TrimSpace(c.Query("longitude"))

	if latStr == "" || lonStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "latitude y longitude son requeridos",
		})
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil || lat < -90 || lat > 90 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "latitude debe ser un numero valido entre -90 y 90",
		})
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil || lon < -180 || lon > 180 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "longitude debe ser un numero valido entre -180 y 180",
		})
	}

	location, err := services.ReverseGeocode(lat, lon)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No se pudo determinar la localidad para las coordenadas indicadas",
		})
	}

	return c.JSON(location)
}
