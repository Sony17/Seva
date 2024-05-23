package handlers

import (
	"fmt"
	"log"
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strings"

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
	log.Println(registerInfo)
	log.Println("registerInfo")

	if err := repositories.SaveUser(&registerInfo.User); err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			return c.JSON(http.StatusConflict, echo.Map{"error": "Email already in use"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register user"})
	}
	fmt.Println(&registerInfo.User.Role)

	switch registerInfo.User.Role {
	case "volunteer":
		// volunteer := registerInfo.Volunteer
		registerInfo.Volunteer.UserID = registerInfo.User.ID
		if err := repositories.SaveVolunteer(&registerInfo.Volunteer); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register volunteer"})
		}
	case "donor":
		// donor := registerInfo.Donor
		registerInfo.Donor.UserID = registerInfo.User.ID
		if err := repositories.SaveDonor(&registerInfo.Donor); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to register donor"})
		}
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "User successfully registered", "user": registerInfo.User})
}
