package repositories

import (
	"errors"
	"log"
	"seva-backend/internal/models"
	"seva-backend/internal/utils"

	"gorm.io/gorm"
)

var db *gorm.DB

func InitRepository() {
	db = utils.DB
}

func SaveToken(blacklistedToken *models.TokenBlacklist) error {
	if db == nil {
		return errors.New("database connection is not initialized")
	}
	return db.Create(blacklistedToken).Error
}

func IsTokenBlacklisted(token string) (bool, error) {
	log.Println("IsTokenBlacklisted1")

	var blacklistedToken models.TokenBlacklist
	if db == nil {
		log.Println("Database connection is not initialized")
		return false, errors.New("database connection is not initialized")
	}

	if err := db.Where("token = ?", token).First(&blacklistedToken).Error; err != nil {
		log.Println("IsTokenBlacklisted2")
		log.Println(err)
		if err == gorm.ErrRecordNotFound {
			log.Println("ErrRecordNotFound")
			return false, nil
		}
		return false, err
	}
	return true, nil
}
