package controllers

import (
	"bookmyshow/database"
	"bookmyshow/middleware"
	"bookmyshow/models"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {
	var input models.User
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	input.Password = string(hash)

	if err := database.DB.Create(&input).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Username already exists"})
	}

	return c.JSON(fiber.Map{"message": "User registered successfully"})
}

func Login(c *fiber.Ctx) error {
	var input models.User
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	var user models.User
	if err := database.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	token, _ := middleware.GenerateJWT(user.Username)
	return c.JSON(fiber.Map{"token": token})
}

func CreateMovie(c *fiber.Ctx) error {
	var movie models.Movie
	if err := c.BodyParser(&movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Create(&movie)
	return c.JSON(movie)
}

func GetMovies(c *fiber.Ctx) error {
	var movies []models.Movie
	database.DB.Find(&movies)
	return c.JSON(movies)
}

func UpdateMovie(c *fiber.Ctx) error {
	id := c.Params("id")
	var movie models.Movie
	if err := database.DB.First(&movie, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Movie not found"})
	}
	if err := c.BodyParser(&movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Save(&movie)
	return c.JSON(movie)
}

func DeleteMovie(c *fiber.Ctx) error {
	id := c.Params("id")
	database.DB.Delete(&models.Movie{}, id)
	return c.JSON(fiber.Map{"message": "Movie deleted successfully"})
}

func CreateTheatre(c *fiber.Ctx) error {
	var theatre models.Theatre
	if err := c.BodyParser(&theatre); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Create(&theatre)
	return c.JSON(theatre)
}

func GetTheatres(c *fiber.Ctx) error {
	var theatres []models.Theatre
	database.DB.Find(&theatres)
	return c.JSON(theatres)
}

func UpdateTheatre(c *fiber.Ctx) error {
	id := c.Params("id")
	var theatre models.Theatre
	if err := database.DB.First(&theatre, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Theatre not found"})
	}
	if err := c.BodyParser(&theatre); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Save(&theatre)
	return c.JSON(theatre)
}

func DeleteTheatre(c *fiber.Ctx) error {
	id := c.Params("id")
	database.DB.Delete(&models.Theatre{}, id)
	return c.JSON(fiber.Map{"message": "Theatre deleted successfully"})
}

func CreateShow(c *fiber.Ctx) error {
	var show models.Show
	if err := c.BodyParser(&show); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Create(&show)
	return c.JSON(show)
}

func GetShows(c *fiber.Ctx) error {
	var shows []models.Show
	database.DB.Find(&shows)
	return c.JSON(shows)
}

func UpdateShow(c *fiber.Ctx) error {
	id := c.Params("id")
	var show models.Show
	if err := database.DB.First(&show, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Show not found"})
	}
	if err := c.BodyParser(&show); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Save(&show)
	return c.JSON(show)
}

func DeleteShow(c *fiber.Ctx) error {
	id := c.Params("id")
	database.DB.Delete(&models.Show{}, id)
	return c.JSON(fiber.Map{"message": "Show deleted successfully"})
}

func CreateBooking(c *fiber.Ctx) error {
	var booking models.Booking
	if err := c.BodyParser(&booking); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Create(&booking)
	return c.JSON(booking)
}

func GetBookings(c *fiber.Ctx) error {
	var bookings []models.Booking
	database.DB.Find(&bookings)
	return c.JSON(bookings)
}

func UpdateBooking(c *fiber.Ctx) error {
	id := c.Params("id")
	var booking models.Booking
	if err := database.DB.First(&booking, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Booking not found"})
	}
	if err := c.BodyParser(&booking); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	database.DB.Save(&booking)
	return c.JSON(booking)
}

func DeleteBooking(c *fiber.Ctx) error {
	id := c.Params("id")
	database.DB.Delete(&models.Booking{}, id)
	return c.JSON(fiber.Map{"message": "Booking deleted successfully"})
}
