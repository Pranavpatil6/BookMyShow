package controller

import (
	"bookmyshow/database"
	"bookmyshow/models"
	"time"

	"github.com/gofiber/fiber/v2"
)


func AddShow(c *fiber.Ctx) error {
	type Req struct {
		MovieID    uint   `json:"movie_id"`
		HallID     uint   `json:"hall_id"`
		StartTime  string `json:"start_time"`
		TotalSeats int    `json:"total_seats"`
	}
	var body Req
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "cannot parse JSON"})
	}

	
	var movie models.Movie
	if err := database.DB.First(&movie, body.MovieID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Movie not found"})
	}
	var hall models.Hall
	if err := database.DB.First(&hall, body.HallID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Cinema hall not found"})
	}
	if body.TotalSeats > hall.Capacity {
		return c.Status(400).JSON(fiber.Map{"error": "total_seats exceeds hall capacity"})
	}

	start, err := time.Parse("2006-01-02 15:04", body.StartTime)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid start_time format (expected YYYY-MM-DD HH:MM)"})
	}
	
	show := models.Show{
		MovieID:        movie.Id,
		HallID:         hall.Id,
		StartTime:      start,
		TotalSeats:     body.TotalSeats,
		AvailableSeats: body.TotalSeats,
	}
	if err := database.DB.Create(&show).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(show)
}

func ListShows(c *fiber.Ctx) error {
	var shows []models.Show
	database.DB.Preload("Movie").Preload("CinemaHall").Find(&shows)
	return c.JSON(shows)
}
