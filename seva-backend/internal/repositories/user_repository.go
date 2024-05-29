package repositories

import (
	"seva-backend/internal/models"
	"seva-backend/internal/utils"
)

func SaveUser(user *models.User) error {
	result := utils.DB.Create(user)
	return result.Error
}

func SaveVolunteer(volunteer *models.Volunteer) error {
	result := utils.DB.Create(volunteer)
	return result.Error
}

func SaveDonor(donor *models.Donor) error {
	result := utils.DB.Create(donor)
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
	result := utils.DB.First(&user, userID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func UpdateUser(user *models.User) error {
	result := utils.DB.Save(user)
	return result.Error
}
