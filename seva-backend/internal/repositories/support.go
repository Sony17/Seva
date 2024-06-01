package repositories

import (
	"seva-backend/internal/models"
)

func SaveSupportTicket(ticket *models.SupportTicket) error {
	return db.Create(ticket).Error
}

func GetAllSupportTickets() ([]models.SupportTicket, error) {
	var tickets []models.SupportTicket
	err := db.Find(&tickets).Error
	return tickets, err
}

func GetSupportTicketByID(id uint) (models.SupportTicket, error) {
	var ticket models.SupportTicket
	err := db.First(&ticket, id).Error
	return ticket, err
}

func UpdateSupportTicket(ticket *models.SupportTicket) error {
	return db.Save(ticket).Error
}
