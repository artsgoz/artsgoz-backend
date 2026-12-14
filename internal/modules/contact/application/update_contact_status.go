package application

import (
	"context"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/validator"
)

type UpdateContactStatus struct {
	repo domain.ContactSubmissionRepository
}

func NewUpdateContactStatus(repo domain.ContactSubmissionRepository) *UpdateContactStatus {
	return &UpdateContactStatus{repo: repo}
}

func (uc *UpdateContactStatus) Execute(ctx context.Context, in UpdateContactStatusInput) (ContactSubmissionOutput, error) {
	if err := validator.Struct(in); err != nil {
		return ContactSubmissionOutput{}, err
	}

	nextStatus, err := domain.ParseStatus(in.Status)
	if err != nil {
		return ContactSubmissionOutput{}, err
	}

	submission, err := uc.repo.FindByID(ctx, in.ID)
	if err != nil {
		return ContactSubmissionOutput{}, err
	}

	if err := submission.UpdateStatus(nextStatus, in.AdminID, in.AdminNote, in.ReplyMessage); err != nil {
		return ContactSubmissionOutput{}, err
	}

	if err := uc.repo.Save(ctx, submission); err != nil {
		return ContactSubmissionOutput{}, err
	}

	return toSubmissionOutput(submission), nil
}
