package routes

import (
	"github.com/gofiber/fiber/v2"

	"movies-api/internal/handlers"
)

func MovieRoutes(app *fiber.App) {
	app.Get("/movies", handlers.GetMovies)
	app.Get("/movies/:id", handlers.GetMovie)

	app.Post("/movies", handlers.CreateMovie)

	app.Put("/movies/:id", handlers.UpdateMovie)

	app.Delete("/movies/:id", handlers.DeleteMovie)
}