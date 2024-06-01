package handlers

import (
	"net/http"
	"os"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
	"gopkg.in/gomail.v2"
)

// SendEmailNotification handler
func SendEmailNotification(c echo.Context) error {
	var email models.EmailNotification
	if err := c.Bind(&email); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	if err := SendEmail(&email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to send email", "details": err.Error()})
	}

	if err := repositories.SaveEmailNotification(&email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to save email notification"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "Email sent successfully", "email": email})
}

// SendSMSNotification handler
func SendSMSNotification(c echo.Context) error {
	var sms models.SMSNotification
	if err := c.Bind(&sms); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	if err := SendSMS(&sms); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to send SMS", "details": err.Error()})
	}

	if err := repositories.SaveSMSNotification(&sms); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to save SMS notification"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "SMS sent successfully", "sms": sms})
}

// SendEmail sends an email notification
func SendEmail(email *models.EmailNotification) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("SMTP_USER"))
	m.SetHeader("To", email.To)
	m.SetHeader("Subject", email.Subject)
	m.SetBody("text/plain", email.Body)

	d := gomail.NewDialer(
		os.Getenv("SMTP_HOST"),
		getEnvAsInt("SMTP_PORT", 587),
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
	)

	return d.DialAndSend(m)
}

func getEnvAsInt(name string, defaultValue int) int {
	valueStr := os.Getenv(name)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func SendSMS(sms *models.SMSNotification) error {
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: os.Getenv("TWILIO_ACCOUNT_SID"),
		Password: os.Getenv("TWILIO_AUTH_TOKEN"),
	})

	params := &openapi.CreateMessageParams{}
	params.SetTo(sms.To)
	params.SetFrom(os.Getenv("TWILIO_PHONE_NUMBER"))
	params.SetBody(sms.Message)

	_, err := client.Api.CreateMessage(params)
	return err
}
