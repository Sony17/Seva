package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name      string     `json:"name"`
	Email     string     `json:"email" gorm:"unique"`
	Password  string     `json:"password"`
	Role      string     `json:"role"`
	Volunteer *Volunteer `json:"volunteer,omitempty"` // Pointer to allow null values
	Donor     *Donor     `json:"donor,omitempty"`     // Pointer to allow null values
}

// Volunteer model
type Volunteer struct {
	gorm.Model
	UserID    uint   `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Skills    string `json:"skills"`
	// Add more volunteer-specific fields
}

// Donor model
type Donor struct {
	gorm.Model
	UserID    uint   `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	DonorType string `json:"donor_type"`
	// Add more donor-specific fields
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
