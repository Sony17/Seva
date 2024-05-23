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
