package handlers

import (
	"encoding/json"
	"fmt"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
	"github.com/agustin-Sanchez9/quemepongo-backend/services"
	"github.com/gofiber/fiber/v2"
)

// recommendationRequest is the weather of a single hour, as the client got it from Open-Meteo.
// Pointer fields let us tell a missing field apart from a zero value.
type recommendationRequest struct {
	Time                     *string  `json:"time"`
	Temperature              *float32 `json:"temperature"`
	ApparentTemperature      *float32 `json:"apparent_temperature"`
	PrecipitationProbability *int     `json:"precipitation_probability"`
	Precipitation            *float32 `json:"precipitation"`
	WindSpeed                *float32 `json:"wind_speed"`
	CloudCover               *int     `json:"cloud_cover"`
	UvIndex                  *float32 `json:"uv_index"`
	IsDay                    *int     `json:"is_day"`
}

func checkFloat(name string, v *float32, min, max float32) error {
	if v == nil {
		return fmt.Errorf("%s es requerido", name)
	}
	if *v < min || *v > max {
		return fmt.Errorf("%s debe estar entre %g y %g", name, min, max)
	}
	return nil
}

func checkInt(name string, v *int, min, max int) error {
	if v == nil {
		return fmt.Errorf("%s es requerido", name)
	}
	if *v < min || *v > max {
		return fmt.Errorf("%s debe estar entre %d y %d", name, min, max)
	}
	return nil
}

// toWeatherSummary validates the request and converts it into a WeatherSummary.
func (r recommendationRequest) toWeatherSummary() (models.WeatherSummary, error) {
	if r.Time == nil || *r.Time == "" || len(*r.Time) > 32 {
		return models.WeatherSummary{}, fmt.Errorf("time es requerido (ej: 2026-12-16T15:00)")
	}

	checks := []error{
		checkFloat("temperature", r.Temperature, -100, 70),
		checkFloat("apparent_temperature", r.ApparentTemperature, -100, 80),
		checkInt("precipitation_probability", r.PrecipitationProbability, 0, 100),
		checkFloat("precipitation", r.Precipitation, 0, 1000),
		checkFloat("wind_speed", r.WindSpeed, 0, 500),
		checkInt("cloud_cover", r.CloudCover, 0, 100),
		checkFloat("uv_index", r.UvIndex, 0, 30),
		checkInt("is_day", r.IsDay, 0, 1),
	}
	for _, err := range checks {
		if err != nil {
			return models.WeatherSummary{}, err
		}
	}

	return models.WeatherSummary{
		Time:                     *r.Time,
		Temperature:              *r.Temperature,
		ApparentTemperature:      *r.ApparentTemperature,
		PrecipitationProbability: *r.PrecipitationProbability,
		Precipitation:            *r.Precipitation,
		WindSpeed:                *r.WindSpeed,
		CloudCover:               *r.CloudCover,
		UvIndex:                  *r.UvIndex,
		IsDay:                    *r.IsDay,
	}, nil
}

// GetRecommendation handles POST /recommendation: it receives the weather of one hour
// and returns the clothing recommendation for it.
func GetRecommendation(c *fiber.Ctx) error {
	var req recommendationRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "El cuerpo debe ser un JSON valido con los datos del clima",
		})
	}

	weather, err := req.toWeatherSummary()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(services.CalculateClothing(weather))
}
