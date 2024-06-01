package models

import "gorm.io/gorm"

// Donation model
type Donation struct {
	gorm.Model
	DonorID   uint    `json:"donor_id"`
	Amount    float64 `json:"amount"`
	ProjectID uint    `json:"project_id"`
	Comment   string  `json:"comment"`
}
