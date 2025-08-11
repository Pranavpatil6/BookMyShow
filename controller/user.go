package controller

import (
	"bookmyshow/database"
	"bookmyshow/models"
	"github.com/gofiber/fiber/v2"
)

func Register(c *fiber.Ctx) error {
	type Userinput struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var Input Userinput
	if err := c.BodyParser(&Input); err != nil {
		return c.Status(400).JSON(fiber.Map{"err": "Invalid input"})
	}

	user := models.User{
		Name:     Input.Name,
		Email:    Input.Email,
		Password: Input.Password,
		Role:     "user",
	}
	database.DB.Create(&user)

	return c.JSON("user created")

}
