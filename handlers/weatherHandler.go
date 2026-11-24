package handlers

import (
	"errors"
	"strconv"
	"time"

	"github.com/agustin-Sanchez9/quemepongo-backend/services"
	"github.com/gofiber/fiber/v2"
)

func GetForecast(c *fiber.Ctx) error {
	lat := c.Query("latitude")
	lon := c.Query("longitude")
	dayStr := c.Query("day")
	hourStr := c.Query("hour")

	if lat == "" || lon == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "latitude y longitude son requeridos",
		})
	}

	latVal, err := strconv.ParseFloat(lat, 64)
	if err != nil || latVal < -90 || latVal > 90 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "latitude debe ser un numero valido entre -90 y 90",
		})
	}

	lonVal, err := strconv.ParseFloat(lon, 64)
	if err != nil || lonVal < -180 || lonVal > 180 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "longitude debe ser un numero valido entre -180 y 180",
		})
	}

	var day int
	if dayStr != "" {
		day, err = strconv.Atoi(dayStr)
		if err != nil || day < 0 || day > 6 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "day debe ser un entero entre 0 y 6",
			})
		}
	}

	var hour int
	if hourStr != "" {
		hour, err = strconv.Atoi(hourStr)
		if err != nil || hour < 0 || hour > 23 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "hour debe ser un entero entre 0 y 23",
			})
		}
	}

	// Obtener pronostico desde open meteo
	forecast, err := services.FetchForecast(lat, lon)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No se pudo obtener el pronostico",
		})
	}

	// Si no se especifico hour, usar la hora actual en la zona horaria de la ubicacion consultada
	if hourStr == "" {
		localNow := time.Now().UTC().Add(time.Duration(forecast.UtcOffsetSeconds) * time.Second)
		hour = localNow.Hour()
	}

	index := 24*day + hour

	response, err := services.CalculateClothing(forecast, index)
	if err != nil {
		if errors.Is(err, services.ErrIndexOutOfBounds) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "El dia y hora solicitados estan fuera del rango del pronostico",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No se pudo calcular la recomendacion de vestimenta",
		})
	}

	return c.JSON(response)
}