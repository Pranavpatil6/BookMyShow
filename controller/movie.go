package controller

import (
	"bookmyshow/database"
	"bookmyshow/models"

	"github.com/gofiber/fiber/v2"
)

func AddMovie(c *fiber.Ctx)error{
	var Movieinput models.Movie

	if err:= c.BodyParser(&Movieinput);err!=nil{
		return c.JSON(fiber.Map{"error":err.Error()})
	}

	database.DB.Create(&Movieinput)
	return c.JSON(Movieinput)
}

func ListMovies(c *fiber.Ctx) error {
	var movies []models.Movie
	database.DB.Find(&movies)
	return c.JSON(movies)
}