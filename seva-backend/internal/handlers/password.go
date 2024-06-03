package handlers

import (
	"net/http"
	"seva-backend/internal/repositories"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func ResetPassword(c echo.Context) error {
	var resetInfo struct {
		Email           string `json:"email"`
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := c.Bind(&resetInfo); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	user, err := repositories.GetUserByEmail(resetInfo.Email)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
	}

	// Check if the current password is correct
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(resetInfo.CurrentPassword)); err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Incorrect current password"})
	}

	// Hash the new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(resetInfo.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash new password"})
	}
	user.Password = string(hashedPassword)

	if err := repositories.UpdateUser(user); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to reset password"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Password reset successfully"})
}
