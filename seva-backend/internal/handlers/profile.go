package handlers

import (
	"net/http"
	"reflect"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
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

	updateStructFields(user, &userUpdate)

	// Handle password separately to ensure it's hashed
	if userUpdate.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userUpdate.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
		}
		user.Password = string(hashedPassword)
	}

	// Update nested Volunteer or Donor details based on role
	if user.Role == "volunteer" && userUpdate.Volunteer != nil {
		updateStructFields(user.Volunteer, userUpdate.Volunteer)
	} else if user.Role == "donor" && userUpdate.Donor != nil {
		updateStructFields(user.Donor, userUpdate.Donor)
	}

	if err := repositories.UpdateUser(user); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update user profile"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Profile updated successfully", "user": user})
}

// updateStructFields updates non-zero fields from src to dst
func updateStructFields(dst, src interface{}) {
	dstVal := reflect.ValueOf(dst).Elem()
	srcVal := reflect.ValueOf(src).Elem()

	for i := 0; i < srcVal.NumField(); i++ {
		srcField := srcVal.Field(i)
		dstField := dstVal.Field(i)

		if !srcField.IsZero() {
			dstField.Set(srcField)
		}
	}
}
