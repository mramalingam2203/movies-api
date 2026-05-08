package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"/home/muthu/Documents/go4/movies-api/internal/database"
	"/home/muthu/Documents/go4/movies-api/internal/models"
)

func main() {
	app := fiber.New()

	database.Connect()

	// Auto migration
	database.DB.AutoMigrate(&models.Movie{})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Movie API running")
	})

	log.Fatal(app.Listen(":3000"))
}