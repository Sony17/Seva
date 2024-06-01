package handlers

import (
	"fmt"
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strconv"

	"github.com/labstack/echo/v4"
)

// CreateProject handler
func CreateProject(c echo.Context) error {
	var project models.Project
	if err := c.Bind(&project); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}
	fmt.Println("create project")
	ngoID := c.Get("userID").(uint)
	project.NGOID = ngoID

	if err := repositories.SaveProject(&project); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to create project"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "Project created successfully", "project": project})
}

// ApproveVolunteerHours handler
func ApproveVolunteerHours(c echo.Context) error {
	projectID, err := strconv.Atoi(c.Param("project_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid project ID"})
	}

	volunteerID, err := strconv.Atoi(c.Param("volunteer_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid volunteer ID"})
	}

	var hoursApproval models.VolunteerHours
	if err := c.Bind(&hoursApproval); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	hoursApproval.ProjectID = uint(projectID)
	hoursApproval.VolunteerID = uint(volunteerID)

	if err := repositories.ApproveVolunteerHours(&hoursApproval); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to approve volunteer hours"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Volunteer hours approved successfully"})
}

// UpdateProject handler
func UpdateProject(c echo.Context) error {
	projectID, err := strconv.Atoi(c.Param("project_id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid project ID"})
	}

	var projectUpdate models.Project
	if err := c.Bind(&projectUpdate); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	project, err := repositories.GetProjectByID(uint(projectID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Project not found"})
	}

	project.Title = projectUpdate.Title
	project.Description = projectUpdate.Description
	project.StartDate = projectUpdate.StartDate
	project.EndDate = projectUpdate.EndDate

	if err := repositories.UpdateProject(project); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update project"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Project updated successfully", "project": project})
}
