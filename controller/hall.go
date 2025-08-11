package controller

import (
	"bookmyshow/database"
	"bookmyshow/models"

	"github.com/gofiber/fiber/v2"
)

func AddHall(c *fiber.Ctx) error {
	var Hallinput models.Hall

	if err := c.BodyParser(&Hallinput); err != nil {
		return c.JSON(fiber.Map{"error": "Invalid details"})
	}

	database.DB.Create(&Hallinput)
	return c.JSON(Hallinput)
}

func ListHalls(c *fiber.Ctx) error {
	var halls []models.Hall
	database.DB.Find(&halls)
	return c.JSON(halls)
}