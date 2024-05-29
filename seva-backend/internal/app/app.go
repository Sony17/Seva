package app

import (
	"log"
	"net/http"
	"seva-backend/internal/handlers"
	"seva-backend/internal/middlewares"

	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo) {
	// Public routes
	e.GET("/HealthCheck", func(c echo.Context) error {
		log.Println("Handling /HealthCheck request")
		return c.String(http.StatusOK, "Hello, World! Welcome to Seva Shrinkhala Backend")
	})
	e.POST("/register", handlers.Register)
	e.POST("/login", handlers.Login)
	e.POST("/logout", handlers.Logout, middlewares.TokenBlacklistMiddleware)
	e.POST("/user/password/reset", handlers.ResetPassword)

	// Protected routes
	userGroup := e.Group("/user")
	userGroup.Use(middlewares.AuthMiddleware)
	userGroup.Use(middlewares.RoleCheckMiddleware("volunteer", "donor"))
	userGroup.Use(middlewares.TokenBlacklistMiddleware)
	userGroup.GET("/profile", handlers.Profile)
	userGroup.PUT("/profile", handlers.UpdateProfile)
}
