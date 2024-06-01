package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strconv"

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

// UpdateSupportTicket handler
func UpdateSupportTicket(c echo.Context) error {
	ticketID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid support ticket ID"})
	}

	var ticketUpdate models.SupportTicket
	if err := c.Bind(&ticketUpdate); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	ticket, err := repositories.GetSupportTicketByID(uint(ticketID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Support ticket not found"})
	}

	ticket.Status = ticketUpdate.Status

	if err := repositories.UpdateSupportTicket(&ticket); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update support ticket"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Support ticket updated successfully", "ticket": ticket})
}
