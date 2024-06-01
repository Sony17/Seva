package models

import "gorm.io/gorm"

type DashboardData struct {
	gorm.Model
	VolunteerID uint   `json:"volunteer_id"`
	Data        string `json:"data"` // This can be expanded to more specific fields
	Description string `json:"description"`
}
