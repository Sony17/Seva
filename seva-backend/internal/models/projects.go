package models

import (
	"gorm.io/gorm"
)

// Project model
type Project struct {
	gorm.Model
	NGOID       uint   `json:"ngo_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
}

// VolunteerHours model
type VolunteerHours struct {
	gorm.Model
	ProjectID   uint   `json:"project_id"`
	VolunteerID uint   `json:"volunteer_id"`
	Hours       int    `json:"hours"`
	Date        string `json:"date"`
}
