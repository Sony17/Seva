package models

import "gorm.io/gorm"

// SupportTicket model
type SupportTicket struct {
	gorm.Model
	UserID      uint   `json:"user_id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Status      string `json:"status"` // Open, In Progress, Closed
}
