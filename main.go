package main

import (
	"github.com/agustin-Sanchez9/quemepongo-backend/handlers"
	"github.com/gofiber/fiber/v2"
)

func main() {
	

	app := fiber.New()

	// app.Get("/home", handlers.GetHome)
	app.Get("/forecast", handlers.GetForecast)

}