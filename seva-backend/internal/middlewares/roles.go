package middlewares

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

// RoleCheckMiddleware restricts access based on user roles
func RoleCheckMiddleware(allowedRoles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			log.Println("role check start")
			// Safely assert userRole from the context
			userRoleInterface := c.Get("role")
			log.Println("role check s", userRoleInterface)

			userRole, ok := userRoleInterface.(string)
			if !ok {
				// Handle the case where userRole is not a string or is missing
				return echo.NewHTTPError(http.StatusUnauthorized, "User role is missing or not a string")
			}
			log.Println("role check s", userRole)

			// Check if the user's role is in the list of allowed roles
			for _, role := range allowedRoles {
				if userRole == role {
					return next(c) // User role is allowed, proceed to the handler
				}
			}

			// User role not allowed, return an error
			return echo.NewHTTPError(http.StatusForbidden, "Access denied for the user role")
		}
	}
}
