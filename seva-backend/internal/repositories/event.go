package repositories

import (
	"seva-backend/internal/models"
)

func SaveEvent(event *models.Event) error {
	return db.Create(event).Error
}

func GetAllEvents() ([]models.Event, error) {
	var events []models.Event
	err := db.Find(&events).Error
	return events, err
}

func GetEventByID(id uint) (models.Event, error) {
	var event models.Event
	err := db.First(&event, id).Error
	return event, err
}

func SaveEventRegistration(eventRegistration *models.EventRegistration) error {
	return db.Create(eventRegistration).Error
}
