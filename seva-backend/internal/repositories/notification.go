package repositories

import (
	"seva-backend/internal/models"
)

func SaveEmailNotification(email *models.EmailNotification) error {
	return db.Create(email).Error
}

func SaveSMSNotification(sms *models.SMSNotification) error {
	return db.Create(sms).Error
}
