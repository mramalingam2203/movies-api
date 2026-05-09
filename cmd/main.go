package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"movies-api/internal/database"
	"movies-api/internal/models"
	"movies-api/routes"
)

func main() {
	app := fiber.New()

	database.Connect()

	database.DB.AutoMigrate(
		&models.Language{},
		&models.Genre{},
		&models.Movie{},
	)
	routes.MovieRoutes(app)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Movie API running")
	})

	log.Fatal(app.Listen(":3000"))
}