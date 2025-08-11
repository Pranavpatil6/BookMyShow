package main

import (
	"bookmyshow/database"
	"bookmyshow/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	database.Connect()
	app.Get("/",func ( c *fiber.Ctx)error  {
		return c.SendString("Test")
	})

	routes.Routes(app)
	 app.Listen(":3000")
}