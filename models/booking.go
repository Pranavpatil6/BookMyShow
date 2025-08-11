package models

type Booking struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	ShowID uint   `json:"show_id"`
	UserID string `json:"user_id"`
}
