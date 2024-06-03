package handlers

import (
	"log"
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strconv"

	"github.com/labstack/echo/v4"
)

// CreateEvent handler
func CreateEvent(c echo.Context) error {
	var event models.Event
	if err := c.Bind(&event); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	if err := repositories.SaveEvent(&event); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to create event"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "Event created successfully", "event": event})
}

// GetAllEvents handler
func GetAllEvents(c echo.Context) error {
	events, err := repositories.GetAllEvents()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get events"})
	}

	return c.JSON(http.StatusOK, events)
}

// GetEventDetails handler
func GetEventDetails(c echo.Context) error {
	eventID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid event ID"})
	}

	event, err := repositories.GetEventByID(uint(eventID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Event not found"})
	}

	return c.JSON(http.StatusOK, event)
}

// RegisterForEvent handler
func RegisterForEvent(c echo.Context) error {
	log.Println("RegisterForEvent")
	eventID, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid event ID"})
	}
	log.Println("userID")

	userID := c.Get("userID").(uint)
	log.Println("userID")
	log.Println(userID)
	eventRegistration := models.EventRegistration{
		EventID: uint(eventID),
		UserID:  userID,
	}

	if err := repositories.SaveEventRegistration(&eventRegistration); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register for event"})
	}
	user, err := repositories.GetUserByID(userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
	}

	// Fetch event details from the database
	event, err := repositories.GetEventByID(uint(eventID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Event not found"})
	}
	// Send email notification
	email := models.EmailNotification{
		To:      user.Email,
		Subject: "Event Registration Confirmation",
		Body:    "Thank you for registering for the event \"" + event.Title + "\". \n\nEvent Details:\n\nTitle: " + event.Title + "\nDescription: " + event.Description + "\nDate: " + event.Date + "\nLocation: " + event.Location + "\n\nWe look forward to your participation.",
	}
	if err := SendEmail(&email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to send email", "details": err.Error()})
	}
	return c.JSON(http.StatusCreated, echo.Map{"message": "Registered for event successfully"})
}
