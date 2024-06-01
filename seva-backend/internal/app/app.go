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
	e.POST("/register/admin", handlers.RegisterAdmin)
	e.POST("/login", handlers.Login)
	e.POST("/logout", handlers.Logout, middlewares.TokenBlacklistMiddleware)
	e.POST("/user/password/reset", handlers.ResetPassword)
	e.POST("/events", handlers.CreateEvent)
	e.GET("/events", handlers.GetAllEvents)
	e.GET("/events/:id", handlers.GetEventDetails)
	e.POST("/events/:id/register", handlers.RegisterForEvent, middlewares.AuthMiddleware)
	e.POST("/feedback", handlers.SubmitFeedback, middlewares.AuthMiddleware)
	e.GET("/donations", handlers.GetAllDonations, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.POST("/support/ticket", handlers.SubmitSupportTicket, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("volunteer", "donor", "ngo", "admin", "individual"))
	e.GET("/support/tickets/:id", handlers.GetSupportTicketByID, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.PUT("/support/tickets/:id", handlers.UpdateSupportTicket, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.GET("/faqs", handlers.GetAllFAQs)
	e.GET("/faqs/:id", handlers.GetFAQByID)
	e.POST("/faqs", handlers.CreateFAQ, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.PUT("/faqs/:id", handlers.UpdateFAQ, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.DELETE("/faqs/:id", handlers.DeleteFAQ, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.GET("/dashboard", handlers.GetDashboardMetrics, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.GET("/reports/donations", handlers.GetDonationReport, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.GET("/reports/volunteer", handlers.GetVolunteerReport, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.POST("/notifications/email", handlers.SendEmailNotification, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))
	e.POST("/notifications/sms", handlers.SendSMSNotification, middlewares.AuthMiddleware, middlewares.RoleCheckMiddleware("admin"))

	// Protected routes
	userGroup := e.Group("/user")
	userGroup.Use(middlewares.AuthMiddleware)
	userGroup.Use(middlewares.RoleCheckMiddleware("volunteer", "donor", "ngo", "admin", "individual"))
	userGroup.Use(middlewares.TokenBlacklistMiddleware)
	userGroup.GET("/profile", handlers.Profile)
	userGroup.PUT("/profile", handlers.UpdateProfile)

	ngoGroup := userGroup.Group("/ngo")
	ngoGroup.Use(middlewares.AuthMiddleware)
	ngoGroup.Use(middlewares.RoleCheckMiddleware("ngo"))
	ngoGroup.POST("/project", handlers.CreateProject)
	ngoGroup.PUT("/project/:project_id", handlers.UpdateProject)
	ngoGroup.POST("/project/:project_id/hours/:volunteer_id/approve", handlers.ApproveVolunteerHours)

	// Donor routes
	donorGroup := userGroup.Group("/donor")
	donorGroup.Use(middlewares.AuthMiddleware)
	donorGroup.Use(middlewares.RoleCheckMiddleware("donor"))
	donorGroup.POST("/donate", handlers.MakeDonation)
	donorGroup.GET("/donations", handlers.GetDonationHistory)

	// Admin routes
	adminGroup := userGroup.Group("/admin")
	adminGroup.Use(middlewares.AuthMiddleware)
	adminGroup.Use(middlewares.RoleCheckMiddleware("admin"))

	adminGroup.GET("/support/tickets", handlers.GetAllSupportTickets)

	// userGroup.Use(middlewares.AuthMiddleware)
	// userGroup.Use(middlewares.RoleCheckMiddleware("volunteer"))
	// volunteerGroup.GET("/dashboard", handlers.VolunteerDashboard)

	// donorGroup := userGroup.Group("/donor")
	// userGroup.Use(middlewares.AuthMiddleware)
	// userGroup.Use(middlewares.RoleCheckMiddleware("donor"))
	// donorGroup.GET("/dashboard", handlers.DonorDashboard)
}
