package handlers

import (
	"fmt"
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
	log.Println("User Registeration")
	var registerInfo models.RegisterInfo
	if err := c.Bind(&registerInfo); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	// user := registerInfo.User
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerInfo.User.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
	}
	registerInfo.User.Password = string(hashedPassword)

	if err := repositories.SaveUser(&registerInfo.User); err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			return c.JSON(http.StatusConflict, echo.Map{"error": "Email already in use"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register user"})
	}
	fmt.Println(&registerInfo.User.Role)

	switch registerInfo.User.Role {
	case "volunteer":
		registerInfo.Volunteer.UserID = registerInfo.User.ID
		if err := repositories.SaveVolunteer(&registerInfo.Volunteer); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register volunteer"})
		}
	case "donor":
		registerInfo.Donor.UserID = registerInfo.User.ID
		if err := repositories.SaveDonor(&registerInfo.Donor); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register donor"})
		}
	}
	registerInfo.User.Password = ""
	return c.JSON(http.StatusCreated, echo.Map{"message": "User successfully registered", "user": registerInfo.User})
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
