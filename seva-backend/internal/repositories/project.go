package repositories

import (
	"seva-backend/internal/models"
)

func SaveProject(project *models.Project) error {
	return db.Create(project).Error
}

func ApproveVolunteerHours(hoursApproval *models.VolunteerHours) error {
	return db.Create(hoursApproval).Error
}

func GetProjectByID(projectID uint) (*models.Project, error) {
	var project models.Project
	if err := db.First(&project, projectID).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

func UpdateProject(project *models.Project) error {
	return db.Save(project).Error
}
