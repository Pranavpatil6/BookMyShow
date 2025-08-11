package controller

import (
	"bookmyshow/database"
	"bookmyshow/models"
	"github.com/gofiber/fiber/v2"
)

func BookTicket(c *fiber.Ctx) error {
	var body struct {
		ShowID uint   `json:"show_id"`
		UserID string `json:"user_id"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request data",})
	}
	
	var show models.Show
	if err := database.DB.First(&show, body.ShowID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Show not found"})
	}

	if show.AvailableSeats <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "No seats left"})
	}

	var existing models.Booking
	if err := database.DB.Where("show_id = ? AND user_id = ?", body.ShowID, body.UserID).First(&existing).Error; err == nil {
		return c.Status(400).JSON(fiber.Map{"error": "User already booked"})
	}

	show.AvailableSeats--
	database.DB.Save(&show)

	booking := models.Booking{
		ShowID: body.ShowID,
		UserID: body.UserID,
	}
	database.DB.Create(&booking)

	return c.Status(201).JSON(fiber.Map{"message": "Booking successful",})
}

func ListBookings(c *fiber.Ctx) error {
	var bookings []models.Booking
	database.DB.Find(&bookings)
	return c.JSON(bookings)
}
