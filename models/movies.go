package models

type Movie struct {
	Id          uint   `json:"id" gorm:"primaryKey"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    string `json:"duration"`
	Rating      string `json:"rating"`
	Show        []Show `gorm:"foreignKey:MovieID"`
}
