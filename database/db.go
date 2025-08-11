package database

import (
	"bookmyshow/models"
	"fmt"
	"log"
	// "os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
func Connect(){
	dsn:="host=localhost user=postgres password=pranav@1416 dbname=BookMyshow port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn))
	if err !=nil{
		log.Fatal("failed to connect")
	}

	DB =db

	DB.AutoMigrate(&models.User{},&models.Hall{},&models.Movie{},&models.Show{},&models.Booking{})
	fmt.Println("db connectd")
}