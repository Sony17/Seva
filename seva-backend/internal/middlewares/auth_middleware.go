package middlewares

import (
	"log"
	"net/http"
	"seva-backend/internal/utils"
	"strings"

	"github.com/labstack/echo/v4"
)

func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		log.Println("Authenticating request")
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Missing token"})
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid token"})
		}

		if userID, ok := claims["user_id"].(float64); ok {
			c.Set("userID", uint(userID))
		} else {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid user ID format"})
		}

		if role, ok := claims["role"].(string); ok {
			c.Set("role", role)
		} else {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "User role is missing"})
		}

		return next(c)
	}
}
