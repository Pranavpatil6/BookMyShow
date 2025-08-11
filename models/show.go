package models

import "time"

type Show struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	MovieID        uint      `json:"movie_id"`
	HallID         uint      `json:"hall_id"`
	StartTime      time.Time `json:"start_time"`
	TotalSeats     int       `json:"total_seats"`
	AvailableSeats int       `json:"available_seats"`
}