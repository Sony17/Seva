package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"

	"github.com/labstack/echo/v4"
)

// MakeDonation handler
func MakeDonation(c echo.Context) error {
	var donation models.Donation
	if err := c.Bind(&donation); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	donorID := c.Get("userID").(uint)
	donation.DonorID = donorID

	if err := repositories.SaveDonation(&donation); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to make donation"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "Donation made successfully", "donation": donation})
}

// GetDonationHistory handler
func GetDonationHistory(c echo.Context) error {
	donorID := c.Get("userID").(uint)

	donations, err := repositories.GetDonationsByDonorID(donorID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get donation history"})
	}

	return c.JSON(http.StatusOK, donations)
}

// GetAllDonations handler
func GetAllDonations(c echo.Context) error {
	donations, err := repositories.GetAllDonations()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get all donations"})
	}

	return c.JSON(http.StatusOK, donations)
}
