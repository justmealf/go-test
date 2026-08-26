package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"helpdesk-backend/internal/domain"
	"helpdesk-backend/internal/pkg/storage"
	"helpdesk-backend/internal/repository"
)

type TicketHandler struct {
	repo    repository.TicketRepository
	storage storage.StorageClient
}

func NewTicketHandler(repo repository.TicketRepository, storage storage.StorageClient) *TicketHandler {
	return &TicketHandler{repo: repo, storage: storage}
}

func (h *TicketHandler) Create(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uuid.UUID)

	var input domain.CreateTicketInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "error": err.Error()})
		return
	}

	priority := input.Priority
	if priority == "" {
		priority = domain.PriorityMedium
	}

	ticket := domain.Ticket{
		ID:          uuid.New(),
		Title:       input.Title,
		Description: input.Description,
		Priority:    priority,
		Status:      domain.StatusOpen,
		ReporterID:  userID,
	}

	if err := h.repo.Create(&ticket); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to create ticket", "error": err})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": ticket})
}

func (h *TicketHandler) GetAll(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userRoleVal, _ := c.Get("user_role")

	userID := userIDVal.(uuid.UUID)
	userRole := userRoleVal.(string)

	tickets, err := h.repo.FindAll(userID, userRole)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to fetch tickets"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": tickets})
}

func (h *TicketHandler) UpdateStatus(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := uuid.Parse(ticketIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ticket ID"})
		return
	}

	var input domain.UpdateTicketStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "error": err.Error()})
		return
	}

	ticket, err := h.repo.FindByID(ticketID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Ticket not found"})
		return
	}

	ticket.Status = input.Status
	if input.AssigneeID != nil {
		ticket.AssigneeID = input.AssigneeID
	}

	if err := h.repo.Update(ticket); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to update ticket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": ticket})
}

func (h *TicketHandler) UploadAttachment(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := uuid.Parse(ticketIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ticket ID"})
		return
	}

	_, err = h.repo.FindByID(ticketID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Ticket not found"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "File is required"})
		return
	}
	defer file.Close()

	// Format nama file unik di MinIO agar tidak bentrok
	objectName := fmt.Sprintf("%s/%s-%s", ticketID.String(), uuid.New().String(), header.Filename)
	contentType := header.Header.Get("Content-Type")

	fileURL, err := h.storage.UploadFile(c.Request.Context(), "", objectName, file, header.Size, contentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to upload file to MinIO", "error": err.Error()})
		return
	}

	attachment := domain.Attachment{
		ID:       uuid.New(),
		TicketID: ticketID,
		FileName: header.Filename,
		FileURL:  fileURL,
		FileSize: header.Size,
		MimeType: contentType,
	}

	if err := h.repo.SaveAttachment(&attachment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to save attachment metadata"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": attachment})
}
