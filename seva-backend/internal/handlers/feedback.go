package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"

	"github.com/labstack/echo/v4"
)

// SubmitFeedback handler
func SubmitFeedback(c echo.Context) error {
	var feedback models.Feedback
	if err := c.Bind(&feedback); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	// Get the user ID from the context
	userIDInterface := c.Get("userID")
	if userIDInterface == nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User ID missing from context"})
	}

	userID, ok := userIDInterface.(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid user ID format"})
	}

	feedback.UserID = userID

	if err := repositories.SaveFeedback(&feedback); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to submit feedback"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "Feedback submitted successfully"})
}

// GetAllFeedback handler
func GetAllFeedback(c echo.Context) error {
	feedbacks, err := repositories.GetAllFeedback()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get feedback"})
	}

	return c.JSON(http.StatusOK, feedbacks)
}
