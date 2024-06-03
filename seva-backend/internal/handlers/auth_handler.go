package handlers

import (
	"log"
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"seva-backend/internal/utils"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func Register(c echo.Context) error {
	log.Println("User Registration")
	var user models.User
	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
	}
	user.Password = string(hashedPassword)

	// Validate role and set nested Volunteer or Donor based on role
	switch user.Role {
	case "volunteer":
		if user.Volunteer == nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Volunteer details missing"})
		}
	case "donor":
		if user.Donor == nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Donor details missing"})
		}
	case "ngo":
		if user.NGO == nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "NGO details missing"})
		}
	case "individual":
		if user.Individual == nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Individual details missing"})
		}
	default:
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid role"})
	}

	// Save the user along with nested Volunteer or Donor
	if err := repositories.SaveUser(&user); err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			return c.JSON(http.StatusConflict, echo.Map{"error": "Email already in use"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register user"})
	}

	// Clear the password before sending the response
	user.Password = ""

	// Send email notification
	email := models.EmailNotification{
		To:      user.Email,
		Subject: "Welcome to Seva Shrinkhala",
		Body:    "Thank you for joining Seva Shrinkhala. We are excited to have you with us.",
	}
	if err := SendEmail(&email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to send email", "details": err.Error()})
	}
	return c.JSON(http.StatusCreated, echo.Map{"message": "User successfully registered", "user": user})
}

// Register Admin handler
func RegisterAdmin(c echo.Context) error {
	log.Println("Admin Registration")
	var user models.User
	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	if user.Role != "admin" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid role"})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
	}
	user.Password = string(hashedPassword)

	if err := repositories.SaveUser(&user); err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			return c.JSON(http.StatusConflict, echo.Map{"error": "Email already in use"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register admin"})
	}

	user.Password = ""
	// Send email notification
	email := models.EmailNotification{
		To:      user.Email,
		Subject: "Welcome to Seva Shrinkhala",
		Body:    "Thank you for joining Seva Shrinkhala as Admin. We are excited to have you with us.",
	}
	if err := SendEmail(&email); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to send email", "details": err.Error()})
	}
	return c.JSON(http.StatusCreated, echo.Map{"message": "Admin successfully registered", "user": user})
}
func Login(c echo.Context) error {
	creds := new(models.Credentials)
	if err := c.Bind(creds); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	user, err := repositories.GetUserByEmail(creds.Email)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid credentials"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid credentials"})
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to generate token"})
	}

	return c.JSON(http.StatusOK, echo.Map{"token": token, "user": user})
}

func Logout(c echo.Context) error {
	log.Println("logout")
	token := c.Request().Header.Get("Authorization")
	if token == "" {
		c.Logger().Error("Authorization header missing")
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Authorization header missing"})
	}
	token = strings.TrimPrefix(token, "Bearer ")

	expiryTime := time.Now().Add(time.Hour * 1) // Adjust the token expiry time if needed
	blacklistedToken := models.TokenBlacklist{
		Token:     token,
		ExpiresAt: expiryTime,
	}

	// Log the token and expiration time for debugging
	c.Logger().Infof("Blacklisting token: %s, expires at: %s", token, expiryTime)

	if err := repositories.SaveToken(&blacklistedToken); err != nil {
		c.Logger().Errorf("Failed to save blacklisted token: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to blacklist token"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Logged out successfully"})
}
