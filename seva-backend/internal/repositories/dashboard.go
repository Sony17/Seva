package repositories

import (
	"seva-backend/internal/models"
)

func GetTotalDonations() (int, error) {
	var count int64
	if err := db.Model(&models.Donation{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

func GetTotalVolunteers() (int, error) {
	var count int64
	if err := db.Model(&models.Volunteer{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

func GetTotalProjects() (int, error) {
	var count int64
	if err := db.Model(&models.Project{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

func GetTotalDonationsAmount() (float64, error) {
	var total float64
	if err := db.Model(&models.Donation{}).Select("SUM(amount)").Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func GetNumberOfDonations() (int, error) {
	var count int64
	if err := db.Model(&models.Donation{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

func GetTotalVolunteerHours() (int, error) {
	var total int64
	if err := db.Model(&models.VolunteerHours{}).Select("SUM(hours)").Scan(&total).Error; err != nil {
		return 0, err
	}
	return int(total), nil
}

func GetNumberOfVolunteers() (int, error) {
	var count int64
	if err := db.Model(&models.Volunteer{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}
