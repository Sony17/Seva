package repositories

import (
	"seva-backend/internal/models"
)

func SaveFAQ(faq *models.FAQ) error {
	return db.Create(faq).Error
}

func GetAllFAQs() ([]models.FAQ, error) {
	var faqs []models.FAQ
	err := db.Find(&faqs).Error
	return faqs, err
}

func GetFAQByID(id uint) (models.FAQ, error) {
	var faq models.FAQ
	err := db.First(&faq, id).Error
	return faq, err
}

func UpdateFAQ(faq *models.FAQ) error {
	return db.Save(faq).Error
}

func DeleteFAQ(id uint) error {
	return db.Delete(&models.FAQ{}, id).Error
}
