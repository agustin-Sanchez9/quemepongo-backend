package main

import (
	"log"
	"os"

	"github.com/agustin-Sanchez9/quemepongo-backend/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	app := fiber.New(fiber.Config{
		ErrorHandler: handlers.CustomErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", handlers.HealthCheck)
	app.Get("/forecast", handlers.GetForecast)
	app.Get("/locations", handlers.GetLocations)
	app.Get("/locations/reverse", handlers.GetReverseLocation)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}