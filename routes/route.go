package routes

import (
	"bookmyshow/controller"

	"github.com/gofiber/fiber/v2"
)

func Routes(app *fiber.App){
	app.Post("/register", controller.Register)
	app.Get("/movies",controller.ListMovies)
	app.Post("/movie",controller.AddMovie)

	app.Get("/hall",controller.ListHalls)
	app.Post("/hall",controller.AddHall)

	app.Get("/show", controller.ListShows)
	app.Post("/show",controller.AddShow)
	
	app.Post("/booking", controller.BookTicket)
	app.Get("/booking" , controller.ListBookings)
}