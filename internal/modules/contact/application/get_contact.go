package application

import (
	"context"
	"strings"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
)

type GetContact struct {
	repo domain.ContactSubmissionRepository
}

func NewGetContact(repo domain.ContactSubmissionRepository) *GetContact {
	return &GetContact{repo: repo}
}

func (uc *GetContact) Execute(ctx context.Context, id string) (ContactSubmissionOutput, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return ContactSubmissionOutput{}, apperr.Validation("contact id is required", map[string]string{
			"id": "is required",
		})
	}

	submission, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return ContactSubmissionOutput{}, err
	}
	if submission.DeletedAt != nil {
		return ContactSubmissionOutput{}, apperr.NotFound("contact submission not found")
	}

	return toSubmissionOutput(submission), nil
}
