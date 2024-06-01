package models

import "gorm.io/gorm"

type DashboardData struct {
	gorm.Model
	VolunteerID uint   `json:"volunteer_id"`
	Data        string `json:"data"` // This can be expanded to more specific fields
	Description string `json:"description"`
}
type DashboardMetrics struct {
	TotalDonations  int `json:"total_donations"`
	TotalVolunteers int `json:"total_volunteers"`
	TotalProjects   int `json:"total_projects"`
}
type DonationReport struct {
	TotalDonationsAmount float64 `json:"total_donations_amount"`
	NumberOfDonations    int     `json:"number_of_donations"`
}
type VolunteerReport struct {
	TotalVolunteerHours int `json:"total_volunteer_hours"`
	NumberOfVolunteers  int `json:"number_of_volunteers"`
}
