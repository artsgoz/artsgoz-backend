package application

import (
	"context"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/validator"
)

type SubmitContact struct {
	repo domain.ContactSubmissionRepository
}

func NewSubmitContact(repo domain.ContactSubmissionRepository) *SubmitContact {
	return &SubmitContact{repo: repo}
}

func (uc *SubmitContact) Execute(ctx context.Context, in SubmitContactInput) (SubmitContactOutput, error) {
	if err := validator.Struct(in); err != nil {
		return SubmitContactOutput{}, err
	}

	category, err := domain.ParseCategory(in.Category)
	if err != nil {
		return SubmitContactOutput{}, err
	}

	submission, err := domain.NewContactSubmission(domain.NewSubmissionParams{
		UserID:    in.UserID,
		Name:      in.Name,
		StudentID: in.StudentID,
		Email:     in.Email,
		Category:  category,
		Message:   in.Message,
	})
	if err != nil {
		return SubmitContactOutput{}, err
	}

	if err := uc.repo.Create(ctx, submission); err != nil {
		return SubmitContactOutput{}, err
	}

	return SubmitContactOutput{
		ID:        submission.ID,
		Status:    string(submission.Status),
		CreatedAt: submission.CreatedAt,
	}, nil
}
