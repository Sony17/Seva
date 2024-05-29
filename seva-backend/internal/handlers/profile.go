package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"

	"github.com/labstack/echo/v4"
)

func Profile(c echo.Context) error {
	userID := c.Get("userID").(uint)
	user, err := repositories.GetUserByID(userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
	}
	return c.JSON(http.StatusOK, user)
}
func UpdateProfile(c echo.Context) error {
	userID := c.Get("userID").(uint)
	var userUpdate models.User
	if err := c.Bind(&userUpdate); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	user, err := repositories.GetUserByID(userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
	}

	user.Name = userUpdate.Name
	user.Email = userUpdate.Email

	if err := repositories.UpdateUser(user); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update user profile"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Profile updated successfully", "user": user})
}
