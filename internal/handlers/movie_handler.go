package handlers

import (
//	"strconv"

	"github.com/gofiber/fiber/v2"

	"movies-api/internal/database"
	"movies-api/internal/models"
)

func GetMovies(c *fiber.Ctx) error {
	var movies []models.Movie

	database.DB.Preload("Language").
		Preload("Genres").
		Find(&movies)

	return c.JSON(movies)
}

func GetMovie(c *fiber.Ctx) error {
	id := c.Params("id")

	var movie models.Movie

	database.DB.Preload("Language").
		Preload("Genres").
		First(&movie, id)

	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Movie not found",
		})
	}

	return c.JSON(movie)
}

func CreateMovie(c *fiber.Ctx) error {
	var movie models.Movie

	if err := c.BodyParser(&movie); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	database.DB.Create(&movie)

	return c.Status(201).JSON(movie)
}

func DeleteMovie(c *fiber.Ctx) error {
	id := c.Params("id")

	var movie models.Movie

	result := database.DB.First(&movie, id)

	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Movie not found",
		})
	}

	database.DB.Delete(&movie)

	return c.JSON(fiber.Map{
		"message": "Movie deleted",
	})
}

func UpdateMovie(c *fiber.Ctx) error {
	id := c.Params("id")

	var movie models.Movie

	result := database.DB.First(&movie, id)

	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Movie not found",
		})
	}

	var updatedData models.Movie

	if err := c.BodyParser(&updatedData); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	movie.Title = updatedData.Title
	movie.Description = updatedData.Description
	movie.ReleaseYear = updatedData.ReleaseYear
	movie.DurationMinutes = updatedData.DurationMinutes

	database.DB.Save(&movie)

	return c.JSON(movie)
}