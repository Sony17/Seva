package middlewares

import (
	"log"
	"net/http"
	"seva-backend/internal/repositories"
	"strings"

	"github.com/labstack/echo/v4"
)

func TokenBlacklistMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token := c.Request().Header.Get("Authorization")
		if token == "" {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Authorization header missing"})
		}
		token = strings.TrimPrefix(token, "Bearer ")

		isBlacklisted, err := repositories.IsTokenBlacklisted(token)
		log.Println("isBlacklisted", isBlacklisted)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Internal server error"})
		}
		if isBlacklisted {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid token"})
		}

		return next(c)
	}
}
