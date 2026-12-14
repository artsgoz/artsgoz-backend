package application

import (
	"time"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
)

type SubmitContactInput struct {
	UserID    *string `json:"-"`
	Name      string  `json:"name" validate:"required,max=100"`
	StudentID *string `json:"studentId" validate:"omitempty,max=20"`
	Email     string  `json:"email" validate:"required,email,max=254"`
	Category  string  `json:"category" validate:"required,max=50"`
	Message   string  `json:"message" validate:"required,max=2000"`
}

type SubmitContactOutput struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type ContactSubmissionOutput struct {
	ID           string     `json:"id"`
	UserID       *string    `json:"userId,omitempty"`
	Name         string     `json:"name"`
	StudentID    *string    `json:"studentId,omitempty"`
	Email        string     `json:"email"`
	Category     string     `json:"category"`
	Message      string     `json:"message"`
	Status       string     `json:"status"`
	AdminNote    *string    `json:"adminNote,omitempty"`
	ReplyMessage *string    `json:"replyMessage,omitempty"`
	HandledBy    *string    `json:"handledBy,omitempty"`
	ResolvedAt   *time.Time `json:"resolvedAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type ListContactsInput struct {
	Status   string `query:"status"`
	Category string `query:"category"`
	Query    string `query:"q"`
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
}

type ListContactsOutput struct {
	Items      []ContactSubmissionOutput `json:"items"`
	Total      int64                     `json:"total"`
	Page       int                       `json:"page"`
	Limit      int                       `json:"limit"`
	TotalPages int                       `json:"totalPages"`
}

type UpdateContactStatusInput struct {
	ID           string  `json:"-" validate:"required"`
	AdminID      string  `json:"-" validate:"required"`
	Status       string  `json:"status" validate:"required"`
	AdminNote    *string `json:"adminNote" validate:"omitempty,max=2000"`
	ReplyMessage *string `json:"replyMessage" validate:"omitempty,max=4000"`
}

type DeleteContactInput struct {
	ID      string `json:"-" validate:"required"`
	AdminID string `json:"-" validate:"required"`
}

func toSubmissionOutput(s *domain.ContactSubmission) ContactSubmissionOutput {
	return ContactSubmissionOutput{
		ID:           s.ID,
		UserID:       s.UserID,
		Name:         s.Name,
		StudentID:    s.StudentID,
		Email:        s.Email,
		Category:     string(s.Category),
		Message:      s.Message,
		Status:       string(s.Status),
		AdminNote:    s.AdminNote,
		ReplyMessage: s.ReplyMessage,
		HandledBy:    s.HandledBy,
		ResolvedAt:   s.ResolvedAt,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}
