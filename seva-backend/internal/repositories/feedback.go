package repositories

import (
	"seva-backend/internal/models"
)

func SaveFeedback(feedback *models.Feedback) error {
	return db.Create(feedback).Error
}

func GetAllFeedback() ([]models.Feedback, error) {
	var feedbacks []models.Feedback
	err := db.Find(&feedbacks).Error
	return feedbacks, err
}
