package domain

import (
	"strings"

	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

// Status represents the admin handling lifecycle of a ContactSubmission.
type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusResolved   Status = "resolved"
	StatusArchived   Status = "archived"
)

// ParseStatus validates and returns a typed Status value object.
func ParseStatus(raw string) (Status, error) {
	switch Status(strings.ToLower(strings.TrimSpace(raw))) {
	case StatusPending:
		return StatusPending, nil
	case StatusInProgress:
		return StatusInProgress, nil
	case StatusResolved:
		return StatusResolved, nil
	case StatusArchived:
		return StatusArchived, nil
	default:
		return "", apperr.Validation("invalid status", map[string]string{
			"status": "must be one of: pending, in_progress, resolved, archived",
		})
	}
}
