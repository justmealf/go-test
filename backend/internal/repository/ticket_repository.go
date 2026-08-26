package repository

import (
	"helpdesk-backend/internal/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TicketRepository interface {
	Create(ticket *domain.Ticket) error
	FindByID(id uuid.UUID) (*domain.Ticket, error)
	FindAll(userID uuid.UUID, role string) ([]domain.Ticket, error)
	Update(ticket *domain.Ticket) error
	SaveAttachment(attachment *domain.Attachment) error
}

type ticketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{db: db}
}

func (r *ticketRepository) Create(ticket *domain.Ticket) error {
	return r.db.Create(ticket).Error
}

func (r *ticketRepository) FindByID(id uuid.UUID) (*domain.Ticket, error) {
	var ticket domain.Ticket
	err := r.db.Preload("Reporter").Preload("Assignee").First(&ticket, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *ticketRepository) FindAll(userID uuid.UUID, role string) ([]domain.Ticket, error) {
	var tickets []domain.Ticket
	query := r.db.Preload("Reporter").Preload("Assignee").Order("created_at desc")

	// Jika role USER biasa, batasi hanya melihat tiket buatannya sendiri
	if role != "ADMIN" && role != "AGENT" {
		query = query.Where("reporter_id = ?", userID)
	}

	if err := query.Find(&tickets).Error; err != nil {
		return nil, err
	}
	return tickets, nil
}

func (r *ticketRepository) Update(ticket *domain.Ticket) error {
	return r.db.Save(ticket).Error
}

func (r *ticketRepository) SaveAttachment(attachment *domain.Attachment) error {
	return r.db.Create(attachment).Error
}
