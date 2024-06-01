package models

import "gorm.io/gorm"

// FAQ model
type FAQ struct {
	gorm.Model
	Question string `json:"question"`
	Answer   string `json:"answer"`
}
