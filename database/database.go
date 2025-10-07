package database

import (
	"log"

	"bookmyshow/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("bookmyshow.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	DB.AutoMigrate(&models.User{}, &models.Movie{}, &models.Theatre{}, &models.Show{}, &models.Booking{})
}
