package utils

import (
	"log"
	"os"
	"seva-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {

	dsn := os.Getenv("DATABASE_URL")

	// Print the environment variables
	log.Println("DataBase connection String", dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Migrating database...")

	// Automigrate models
	err = db.AutoMigrate(&models.User{}, &models.Volunteer{}, &models.Donor{}, &models.TokenBlacklist{}, &models.NGO{}, &models.Project{}, &models.VolunteerHours{}, &models.Donation{}, &models.Event{}, &models.EventRegistration{}, &models.Feedback{}, &models.SupportTicket{}, &models.FAQ{}, &models.Individual{},
		&models.EmailNotification{}, &models.SMSNotification{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migrated successfully")

	DB = db
}

func CloseDB() {
	db, err := DB.DB()
	if err != nil {
		log.Fatal("Failed to close database:", err)
	}
	db.Close()
}
