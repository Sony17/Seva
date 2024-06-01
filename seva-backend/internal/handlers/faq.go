package handlers

import (
	"net/http"
	"seva-backend/internal/models"
	"seva-backend/internal/repositories"
	"strconv"

	"github.com/labstack/echo/v4"
)

// CreateFAQ handler
func CreateFAQ(c echo.Context) error {
	var faq models.FAQ
	if err := c.Bind(&faq); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	if err := repositories.SaveFAQ(&faq); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to create FAQ"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "FAQ created successfully", "faq": faq})
}

// GetAllFAQs handler
func GetAllFAQs(c echo.Context) error {
	faqs, err := repositories.GetAllFAQs()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to get FAQs"})
	}

	return c.JSON(http.StatusOK, faqs)
}

// GetFAQByID handler
func GetFAQByID(c echo.Context) error {
	faqID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid FAQ ID"})
	}

	faq, err := repositories.GetFAQByID(uint(faqID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "FAQ not found"})
	}

	return c.JSON(http.StatusOK, faq)
}

// UpdateFAQ handler
func UpdateFAQ(c echo.Context) error {
	faqID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid FAQ ID"})
	}

	var faqUpdate models.FAQ
	if err := c.Bind(&faqUpdate); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request data"})
	}

	faq, err := repositories.GetFAQByID(uint(faqID))
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "FAQ not found"})
	}

	faq.Question = faqUpdate.Question
	faq.Answer = faqUpdate.Answer

	if err := repositories.UpdateFAQ(&faq); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update FAQ"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "FAQ updated successfully", "faq": faq})
}

// DeleteFAQ handler
func DeleteFAQ(c echo.Context) error {
	faqID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid FAQ ID"})
	}

	if err := repositories.DeleteFAQ(uint(faqID)); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to delete FAQ"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "FAQ deleted successfully"})
}
