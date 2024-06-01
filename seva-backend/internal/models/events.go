package models

import "gorm.io/gorm"

// Event model
type Event struct {
	gorm.Model
	Title       string `json:"title"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Location    string `json:"location"`
}

// EventRegistration model
type EventRegistration struct {
	gorm.Model
	EventID uint `json:"event_id"`
	UserID  uint `json:"user_id"`
}
