package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"

	"github.com/labstack/echo/v4"
)

// GetDashboardMetrics handler
func GetDashboardMetrics(c echo.Context) error {
	totalDonations, err := repositories.GetTotalDonations()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get total donations"})
	}

	totalVolunteers, err := repositories.GetTotalVolunteers()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get total volunteers"})
	}

	totalProjects, err := repositories.GetTotalProjects()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get total projects"})
	}

	metrics := models.DashboardMetrics{
		TotalDonations:  totalDonations,
		TotalVolunteers: totalVolunteers,
		TotalProjects:   totalProjects,
	}

	return c.JSON(http.StatusOK, metrics)
}

// GetDonationReport handler
func GetDonationReport(c echo.Context) error {
	totalDonationsAmount, err := repositories.GetTotalDonationsAmount()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get total donations amount"})
	}

	numberOfDonations, err := repositories.GetNumberOfDonations()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get number of donations"})
	}

	report := models.DonationReport{
		TotalDonationsAmount: totalDonationsAmount,
		NumberOfDonations:    numberOfDonations,
	}

	return c.JSON(http.StatusOK, report)
}

// GetVolunteerReport handler
func GetVolunteerReport(c echo.Context) error {
	totalVolunteerHours, err := repositories.GetTotalVolunteerHours()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get total volunteer hours"})
	}

	numberOfVolunteers, err := repositories.GetNumberOfVolunteers()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get number of volunteers"})
	}

	report := models.VolunteerReport{
		TotalVolunteerHours: totalVolunteerHours,
		NumberOfVolunteers:  numberOfVolunteers,
	}

	return c.JSON(http.StatusOK, report)
}
