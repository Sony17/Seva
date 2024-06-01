package handlers

// import (
// 	"net/http"
// 	"seva-backend/internal/repositories"

// 	"github.com/labstack/echo/v4"
// )

// // Handler to add dashboard data
// func AddDashboardData(c echo.Context) error {
// 	var input struct {
// 		Data        string `json:"data"`
// 		Description string `json:"description"`
// 	}
// 	if err := c.Bind(&input); err != nil {
// 		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
// 	}

// 	userID := c.Get("userID").(uint)
// 	volunteerID, err := repositories.GetVolunteerIDByUserID(userID)
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get volunteer ID"})
// 	}

// 	if err := repositories.AddDashboardData(volunteerID, input.Data, input.Description); err != nil {
// 		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to add dashboard data"})
// 	}

// 	return c.JSON(http.StatusCreated, echo.Map{"message": "Dashboard data added successfully"})
// }

// // Handler to update dashboard data
// func UpdateDashboardData(c echo.Context) error {
// 	var input struct {
// 		DashboardDataID uint   `json:"dashboard_data_id"`
// 		Data            string `json:"data"`
// 		Description     string `json:"description"`
// 	}
// 	if err := c.Bind(&input); err != nil {
// 		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
// 	}

// 	if err := repositories.UpdateDashboardData(input.DashboardDataID, input.Data, input.Description); err != nil {
// 		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update dashboard data"})
// 	}

// 	return c.JSON(http.StatusOK, echo.Map{"message": "Dashboard data updated successfully"})
// }

// // Handler to fetch volunteer dashboard data
// func VolunteerDashboard(c echo.Context) error {
// 	userID := c.Get("userID").(uint)
// 	dashboardData, err := repositories.GetVolunteerDashboardData(userID)
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to fetch dashboard data"})
// 	}

// 	return c.JSON(http.StatusOK, echo.Map{"data": dashboardData})
// }
