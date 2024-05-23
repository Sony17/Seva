package utils

import (
	"log"
	"os"
	"seva-backend/internal/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {

	// Load the environment variables from the .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dsn := os.Getenv("DATABASE_URL")

	// Print the environment variables
	log.Println("DataBase connection String", dsn)
	// dsn := "postgresql://seva:seva@localhost:5432/seva_db?sslmode=disable"
	// Use the provided DSN for database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Migrating database...")

	// Automigrate models
	err = db.AutoMigrate(&models.User{}, &models.Volunteer{}, &models.Donor{})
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
