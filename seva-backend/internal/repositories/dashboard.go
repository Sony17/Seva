package repositories

import (
	"seva-backend/internal/models"
)

func GetVolunteerIDByUserID(userID uint) (uint, error) {
	var volunteer models.Volunteer
	if err := db.Where("user_id = ?", userID).First(&volunteer).Error; err != nil {
		return 0, err
	}
	return volunteer.ID, nil
}

// func AddDashboardData(volunteerID uint, data, description string) error {
// 	dashboardData := models.DashboardData{
// 		VolunteerID: volunteerID,
// 		Data:        data,
// 		Description: description,
// 	}
// 	return db.Create(&dashboardData).Error
// }

// Function to update dashboard data
// func UpdateDashboardData(dashboardDataID uint, data, description string) error {
// 	var dashboardData models.DashboardData
// 	if err := db.First(&dashboardData, dashboardDataID).Error; err != nil {
// 		return err
// 	}
// 	dashboardData.Data = data
// 	dashboardData.Description = description
// 	return db.Save(&dashboardData).Error
// }

// Function to fetch volunteer dashboard data
// func GetVolunteerDashboardData(userID uint) (interface{}, error) {
// 	var volunteer models.Volunteer
// 	if err := db.Where("user_id = ?", userID).First(&volunteer).Error; err != nil {
// 		return nil, err
// 	}

// 	var dashboardData []models.DashboardData
// 	if err := db.Where("volunteer_id = ?", volunteer.ID).Find(&dashboardData).Error; err != nil {
// 		return nil, err
// 	}

// 	data := struct {
// 		Volunteer      models.Volunteer
// 		DashboardItems []models.DashboardData
// 	}{
// 		Volunteer:      volunteer,
// 		DashboardItems: dashboardData,
// 	}

// 	return data, nil
// }
