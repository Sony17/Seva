package repositories

import (
	"seva-backend/internal/models"
	"seva-backend/internal/utils"
)

func SaveUser(user *models.User) error {
	result := utils.DB.Create(user)
	return result.Error
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	result := utils.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}
func GetUserByID(userID uint) (*models.User, error) {
	var user models.User
	if err := db.Preload("Volunteer").Preload("Donor").Preload("NGO").Preload("Individual").First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUser(user *models.User) error {
	result := utils.DB.Save(user)
	return result.Error
}
