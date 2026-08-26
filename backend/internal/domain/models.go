package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Role & Status Enums
type Role string
type Priority string
type Status string

const (
	RoleAdmin  Role = "ADMIN"
	RoleAgent  Role = "AGENT"
	RoleClient Role = "CLIENT"

	PriorityLow      Priority = "LOW"
	PriorityMedium   Priority = "MEDIUM"
	PriorityHigh     Priority = "HIGH"
	PriorityCritical Priority = "CRITICAL"

	StatusOpen       Status = "OPEN"
	StatusInProgress Status = "IN_PROGRESS"
	StatusResolved   Status = "RESOLVED"
	StatusClosed     Status = "CLOSED"
	StatusRejected   Status = "REJECTED"
)

// User Model
type User struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"type:varchar(100);not null" json:"name"`
	Email     string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"type:varchar(255);not null" json:"-"` // Hidden from JSON
	Role      Role           `gorm:"type:varchar(20);not null;default:'CLIENT'" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Category Model
type Category struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string         `gorm:"type:varchar(50);not null;unique" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Ticket Model
type Ticket struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketNumber string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"ticket_number"` // Contoh: TCK-20260822-001
	Title        string    `gorm:"type:varchar(200);not null" json:"title"`
	Description  string    `gorm:"type:text;not null" json:"description"`
	Priority     Priority  `gorm:"type:varchar(20);not null;default:'MEDIUM'" json:"priority"`
	Status       Status    `gorm:"type:varchar(20);not null;default:'OPEN'" json:"status"`

	// Foreign Keys
	CategoryID *uint     `gorm:"type:bigint" json:"category_id"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`

	ReporterID uuid.UUID `gorm:"type:uuid;not null" json:"reporter_id"`
	Reporter   *User     `gorm:"foreignKey:ReporterID" json:"reporter,omitempty"`

	AssigneeID *uuid.UUID `gorm:"type:uuid" json:"assignee_id,omitempty"`
	Assignee   *User      `gorm:"foreignKey:AssigneeID" json:"assignee,omitempty"`

	// Relationships
	Comments    []TicketComment `gorm:"foreignKey:TicketID" json:"comments,omitempty"`
	Histories   []TicketHistory `gorm:"foreignKey:TicketID" json:"histories,omitempty"`
	Attachments []Attachment    `gorm:"foreignKey:TicketID" json:"attachments,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Ticket Comment
type TicketComment struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketID  uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// Audit Trail / History Changes
type TicketHistory struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketID  uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`
	ActorID   uuid.UUID `gorm:"type:uuid;not null" json:"actor_id"`
	Actor     User      `gorm:"foreignKey:ActorID" json:"actor,omitempty"`
	Action    string    `gorm:"type:varchar(100);not null" json:"action"` // e.g., "STATUS_CHANGED", "ASSIGNED"
	OldValue  string    `gorm:"type:varchar(100)" json:"old_value"`
	NewValue  string    `gorm:"type:varchar(100)" json:"new_value"`
	CreatedAt time.Time `json:"created_at"`
}

// File Attachment (MinIO / S3)
type Attachment struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TicketID  uuid.UUID `gorm:"type:uuid;not null;index" json:"ticket_id"`
	FileName  string    `gorm:"type:varchar(255);not null" json:"file_name"`
	FileURL   string    `gorm:"type:varchar(500);not null" json:"file_url"`
	MimeType  string    `gorm:"type:varchar(100);not null" json:"mime_type"` // Disesuaikan dari FileType ke MimeType
	FileSize  int64     `json:"file_size"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateTicketInput struct {
	Title       string   `json:"title" binding:"required,min=5,max=255"`
	Description string   `json:"description" binding:"required,min=10"`
	Priority    Priority `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH URGENT"`
}

type UpdateTicketStatusInput struct {
	Status     Status     `json:"status" binding:"required,oneof=OPEN IN_PROGRESS RESOLVED CLOSED"`
	AssigneeID *uuid.UUID `json:"assignee_id"`
}

func (Attachment) TableName() string {
	return "ticket_attachments"
}
