package models

import "gorm.io/gorm"

// Feedback model
type Feedback struct {
	gorm.Model
	UserID  uint   `json:"user_id"`
	Comment string `json:"comment"`
	Rating  int    `json:"rating"`
}
