package handlers

import (
	"strconv"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
	"github.com/agustin-Sanchez9/quemepongo-backend/services"
	"github.com/gofiber/fiber/v2"
)

func GetForecast(c *fiber.Ctx) error{
	lat := c.Query("latitude")
	lon := c.Query("longitude")
	dayStr := c.Query("day")
	hourStr := c.Query("hour")

	if lat == "" || lon == "" || dayStr == "" || hourStr == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "latitude, longitude, day y hour son requeridos",
		})
	}

	day, err := strconv.Atoi(dayStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "day debe ser un entero"})
	}

	hour, err := strconv.Atoi(hourStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "hour debe ser un entero"})
	}

	forecast, err := services.FetchForecast(lat, lon)
	if err != nil{
		return c.Status(500).JSON(fiber.Map{"error": "No se pudo obtener el pronostico",})
	}

	index := 24*day + hour

	sunscreen := 0 
	glasses := 0
	umbrella := 0 
	hat := 0
	jacket := 0
	hoodie := 0
	tshirt := 0
	pants := 0
	socks := 0
	footewear := 0


	if forecast.Hourly.Uv_index[index] > 5{
		sunscreen = 1
	}

	if forecast.Hourly.Cloud_cover[index] < 10 && forecast.Hourly.Is_day[index] == 1{
		glasses = 1
		hat = 1
	}

	if forecast.Hourly.Precipitation_probability[index] >= 70{
		umbrella = 1
		jacket = 1
	}

	
	response := models.Response{
		Sunscreen: sunscreen,
		Glasses: glasses,
		Umbrella: umbrella,
		Hat: hat,
		Jacket: jacket, 
		Hoodie: hoodie,
		Tshirt: tshirt,
		Pants: pants,
		Socks: socks,
		Footewear: footewear,
	}

	return c.JSON(response)
}