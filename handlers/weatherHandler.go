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

	// Obtener pronostico desde open meteo
	forecast, err := services.FetchForecast(lat, lon)
	if err != nil{
		return c.Status(500).JSON(fiber.Map{"error": "No se pudo obtener el pronostico",})
	}

	index := 24*day + hour

	// Inicializacion de variables 
	sunscreen := 0 
	glasses := 0
	umbrella := 0 
	hat := 0
	jacket := 0
	hoodie := 0
	tshirt := 0
	pants := 0
	socks := 0
	footwear := 0

	/////////////////////////////////////// Determinacion de protector solar ///////////////////////////////////////////////////////////////
	// si uv_index entre 5 y 8 recomendar protector si se estara mas de 60min al sol
	if forecast.Hourly.Uv_index[index] >= 5 && forecast.Hourly.Uv_index[index] < 9{
		sunscreen = 1
	}
	// si uv_index entre 9 y 13 recomendar protector si se estara mas de 30min al sol
	if forecast.Hourly.Uv_index[index] >= 9 && forecast.Hourly.Uv_index[index] < 14{
		sunscreen = 2
	}
	// si uv_index mas de 14 recomendar protector si se estara mas de 10min al sol
	if forecast.Hourly.Uv_index[index] >= 14{
		sunscreen = 3
	}

	/////////////////////////////////////// Determinacion de anteojos y gorro  ///////////////////////////////////////////////////////////////
	// si esta nublado en menos de un 20% y es de dia recomendar
	if forecast.Hourly.Cloud_cover[index] <= 20 && forecast.Hourly.Is_day[index] == 1{
		glasses = 1
		hat = 1
	}

	/////////////////////////////////////// Determiancion de paraguas y campera ///////////////////////////////////////////////////////////////
	// Si prob lluvia superior a 70% se considera suficiente para recomendar paraguas y campera
	if forecast.Hourly.Precipitation_probability[index] >= 70 && forecast.Hourly.Precipitation[index] > 4{
		umbrella = 1
		if forecast.Hourly.Apparent_temperature[index] <= 20{
			jacket = 1
		}
	}
	if forecast.Hourly.Apparent_temperature[index] <= 10{
		jacket = 1
	}
	if forecast.Hourly.Wind_speed[index] > 20 && forecast.Hourly.Apparent_temperature[index] <= 20 {
		jacket = 1
	}
	

	/////////////////////////////////////// Determinacion de buzo ///////////////////////////////////////////////////////////////
	// Menos de 23 grados recomendar
	if forecast.Hourly.Apparent_temperature[index] <= 23{
		hoodie = 1
	}
	if forecast.Hourly.Wind_speed[index] > 20 && forecast.Hourly.Apparent_temperature[index] <= 25{
		hoodie = 1
	}


	/////////////////////////////////////// Determinacion de remera ///////////////////////////////////////////////////////////////
	// Mas de 30 grados musculosa
	if forecast.Hourly.Apparent_temperature[index] >= 30{
		tshirt = 0
	}
	// Entre 15 y 30 grados remera corta
	if forecast.Hourly.Apparent_temperature[index] >= 10 && forecast.Hourly.Apparent_temperature[index] < 30{
		tshirt = 1
	}
	// Menos de 15 grados remera larga
	if forecast.Hourly.Apparent_temperature[index] < 10{
		tshirt = 2
	}


	/////////////////////////////////////// Determinacion de pantalones ///////////////////////////////////////////////////////////////
	// Mas de 25 grados recomendar pantalon corto, de lo contrario recomendar largo
	if forecast.Hourly.Apparent_temperature[index] >= 25{
		pants = 0
	} else {
		pants = 1
	}

	
	/////////////////////////////////////// Determinacion de calzado ///////////////////////////////////////////////////////////////
	if forecast.Hourly.Precipitation[index] > 7{
		footwear = 2
	} else {
		if forecast.Hourly.Apparent_temperature[index] > 30{
			footwear = 0
		} else {
			footwear = 1
		}
	}


	/////////////////////////////////////// Determinacion de medias ///////////////////////////////////////////////////////////////
	if footwear == 0{
		socks = 0
	} else {
		if forecast.Hourly.Apparent_temperature[index] > 10{
			socks = 1
		} else {
			socks = 2
		}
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
		Footwear: footwear,
	}

	return c.JSON(response)
}