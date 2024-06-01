package repositories

import (
	"seva-backend/internal/models"
)

func SaveDonation(donation *models.Donation) error {
	return db.Create(donation).Error
}

func GetDonationsByDonorID(donorID uint) ([]models.Donation, error) {
	var donations []models.Donation
	err := db.Where("donor_id = ?", donorID).Find(&donations).Error
	return donations, err
}

func GetAllDonations() ([]models.Donation, error) {
	var donations []models.Donation
	err := db.Find(&donations).Error
	return donations, err
}
