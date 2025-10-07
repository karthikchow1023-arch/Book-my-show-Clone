package main

import (
	"bookmyshow/controllers"
	"bookmyshow/database"
	"bookmyshow/middleware"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	database.ConnectDB()

	app.Post("/register", controllers.Register)
	app.Post("/login", controllers.Login)

	app.Post("/movies", controllers.CreateMovie)
	app.Get("/movies", controllers.GetMovies)
	app.Put("/movies/:id", controllers.UpdateMovie)
	app.Delete("/movies/:id", controllers.DeleteMovie)

	app.Post("/theatres", controllers.CreateTheatre)
	app.Get("/theatres", controllers.GetTheatres)
	app.Put("/theatres/:id", controllers.UpdateTheatre)
	app.Delete("/theatres/:id", controllers.DeleteTheatre)

	app.Post("/shows", controllers.CreateShow)
	app.Get("/shows", controllers.GetShows)
	app.Put("/shows/:id", controllers.UpdateShow)
	app.Delete("/shows/:id", controllers.DeleteShow)

	bookings := app.Group("/bookings", middleware.JWTMiddleware())
	bookings.Post("/", controllers.CreateBooking)
	bookings.Get("/", controllers.GetBookings)
	bookings.Put("/:id", controllers.UpdateBooking)
	bookings.Delete("/:id", controllers.DeleteBooking)

	app.Listen(":3000")
}
