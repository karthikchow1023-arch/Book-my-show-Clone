package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `json:"username" gorm:"unique"`
	Password string `json:"password"`
}

type Movie struct {
	gorm.Model
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    int     `json:"duration"`
	Genre       string  `json:"genre"`
	Language    string  `json:"language"`
}

type Theatre struct {
	gorm.Model
	Name    string `json:"name"`
	City    string `json:"city"`
	Address string `json:"address"`
}

type Show struct {
	gorm.Model
	MovieID   uint    `json:"movie_id"`
	TheatreID uint    `json:"theatre_id"`
	StartTime string  `json:"start_time"`
	EndTime   string  `json:"end_time"`
	Price     float64 `json:"price"`
}

type Booking struct {
	gorm.Model
	UserName string  `json:"user_name"`
	ShowID   uint    `json:"show_id"`
	Seats    int     `json:"seats"`
	Total    float64 `json:"total"`
}
