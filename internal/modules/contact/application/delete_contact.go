package application

import (
	"context"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/domain"
	"github.com/artsgoz/artsgoz-backend/internal/platform/validator"
)

type DeleteContact struct {
	repo domain.ContactSubmissionRepository
}

func NewDeleteContact(repo domain.ContactSubmissionRepository) *DeleteContact {
	return &DeleteContact{repo: repo}
}

func (uc *DeleteContact) Execute(ctx context.Context, in DeleteContactInput) error {
	if err := validator.Struct(in); err != nil {
		return err
	}

	submission, err := uc.repo.FindByID(ctx, in.ID)
	if err != nil {
		return err
	}

	if err := submission.SoftDelete(in.AdminID); err != nil {
		return err
	}

	return uc.repo.Save(ctx, submission)
}
