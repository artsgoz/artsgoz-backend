package domain

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

const (
	maxNameRunes         = 100
	minMessageRunes      = 5
	maxMessageRunes      = 2000
	maxAdminNoteRunes    = 2000
	maxReplyMessageRunes = 4000
)

var studentIDPattern = regexp.MustCompile(`^[0-9]{10}$`)

// ContactSubmission is the aggregate root representing a user-submitted question
// sent from the Help/FAQ page to the admin backend.
type ContactSubmission struct {
	ID           string
	UserID       *string
	Name         string
	StudentID    *string
	Email        string
	Category     Category
	Message      string
	Status       Status
	AdminNote    *string
	ReplyMessage *string
	HandledBy    *string
	ResolvedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

type NewSubmissionParams struct {
	UserID    *string
	Name      string
	StudentID *string
	Email     string
	Category  Category
	Message   string
}

// NewContactSubmission constructs a validated ContactSubmission in pending status.
func NewContactSubmission(p NewSubmissionParams) (*ContactSubmission, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return nil, apperr.Validation("name must be 1..100 characters", map[string]string{
			"name": "must be between 1 and 100 characters",
		})
	}

	email := strings.ToLower(strings.TrimSpace(p.Email))
	if email == "" {
		return nil, apperr.Validation("email is required", map[string]string{
			"email": "is required",
		})
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return nil, apperr.Validation("invalid email address", map[string]string{
			"email": "must be a valid email address",
		})
	}

	var studentID *string
	if p.StudentID != nil {
		trimmed := strings.TrimSpace(*p.StudentID)
		if trimmed != "" {
			if !studentIDPattern.MatchString(trimmed) {
				return nil, apperr.Validation("invalid studentId", map[string]string{
					"studentId": "must be a 10-digit student ID",
				})
			}
			studentID = &trimmed
		}
	}

	var userID *string
	if p.UserID != nil {
		if trimmed := strings.TrimSpace(*p.UserID); trimmed != "" {
			userID = &trimmed
		}
	}

	if p.Category == "" {
		return nil, apperr.Validation("category is required", map[string]string{
			"category": "is required",
		})
	}

	message := strings.TrimSpace(p.Message)
	msgLen := utf8.RuneCountInString(message)
	if msgLen < minMessageRunes || msgLen > maxMessageRunes {
		return nil, apperr.Validation("message must be 5..2000 characters", map[string]string{
			"message": "must be between 5 and 2000 characters",
		})
	}

	now := time.Now().UTC()
	return &ContactSubmission{
		ID:        uuid.NewString(),
		UserID:    userID,
		Name:      name,
		StudentID: studentID,
		Email:     email,
		Category:  p.Category,
		Message:   message,
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// UpdateStatus transitions the submission status and records admin handling metadata.
func (s *ContactSubmission) UpdateStatus(next Status, adminID string, adminNote, replyMessage *string) error {
	if s.DeletedAt != nil {
		return apperr.NotFound("contact submission not found")
	}

	adminID = strings.TrimSpace(adminID)
	if adminID == "" {
		return apperr.Unauthorized("admin identity is required")
	}

	if adminNote != nil {
		trimmed := strings.TrimSpace(*adminNote)
		if utf8.RuneCountInString(trimmed) > maxAdminNoteRunes {
			return apperr.Validation("adminNote exceeds maximum length", map[string]string{
				"adminNote": "must be at most 2000 characters",
			})
		}
		if trimmed == "" {
			s.AdminNote = nil
		} else {
			s.AdminNote = &trimmed
		}
	}

	if replyMessage != nil {
		trimmed := strings.TrimSpace(*replyMessage)
		if utf8.RuneCountInString(trimmed) > maxReplyMessageRunes {
			return apperr.Validation("replyMessage exceeds maximum length", map[string]string{
				"replyMessage": "must be at most 4000 characters",
			})
		}
		if trimmed == "" {
			s.ReplyMessage = nil
		} else {
			s.ReplyMessage = &trimmed
		}
	}

	now := time.Now().UTC()
	s.Status = next
	s.HandledBy = &adminID
	s.UpdatedAt = now

	if next == StatusResolved {
		s.ResolvedAt = &now
	} else if next == StatusPending || next == StatusInProgress {
		s.ResolvedAt = nil
	}

	return nil
}

// SoftDelete marks the submission as deleted so it no longer appears in admin listings.
func (s *ContactSubmission) SoftDelete(adminID string) error {
	if s.DeletedAt != nil {
		return apperr.NotFound("contact submission not found")
	}
	adminID = strings.TrimSpace(adminID)
	if adminID == "" {
		return apperr.Unauthorized("admin identity is required")
	}
	now := time.Now().UTC()
	s.DeletedAt = &now
	s.HandledBy = &adminID
	s.UpdatedAt = now
	return nil
}
