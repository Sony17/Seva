package models

import "gorm.io/gorm"

// EmailNotification model
type EmailNotification struct {
	gorm.Model
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// SMSNotification model
type SMSNotification struct {
	gorm.Model
	To      string `json:"to"`
	Message string `json:"message"`
}
