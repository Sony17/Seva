package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strconv"

	"github.com/labstack/echo/v4"
)

// SubmitSupportTicket handler
func SubmitSupportTicket(c echo.Context) error {
	var ticket models.SupportTicket
	if err := c.Bind(&ticket); err != nil {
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

	ticket.UserID = userID
	ticket.Status = "Open"

	if err := repositories.SaveSupportTicket(&ticket); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to submit support ticket"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "Support ticket submitted successfully", "ticket": ticket})
}

// GetAllSupportTickets handler
func GetAllSupportTickets(c echo.Context) error {
	tickets, err := repositories.GetAllSupportTickets()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get support tickets"})
	}

	return c.JSON(http.StatusOK, tickets)
}

// GetSupportTicketByID handler
func GetSupportTicketByID(c echo.Context) error {
	ticketID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid support ticket ID"})
	}

	ticket, err := repositories.GetSupportTicketByID(uint(ticketID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Support ticket not found"})
	}

	return c.JSON(http.StatusOK, ticket)
}
